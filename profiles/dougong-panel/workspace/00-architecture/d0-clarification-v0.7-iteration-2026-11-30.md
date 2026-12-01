# D0 需求澄清报告 — v0.7 版本迭代（跨模块增量）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-11-30 |
| 入口 | `/pipeline`（多代理模式，主会话入口） |
| 启动模式 | 增量（14 个模块均已登记且阶段完成；本轮为跨模块增量 + 工程化包） |
| 用户诉求原话 | 「以及功能列表里还有哪些功能没做，下个版本迭代一起做了」 |
| 版本号 | 含新功能 → 小版本 **v0.7.0**（semver feature→minor，见 docs/RELEASING.md） |

## 0. 背景：功能盘点结论

以 `00-architecture/idea.md`（原始功能列表与里程碑）为起点，对照聚合功能清单、14 份 PRD 的范围与待对齐小节、前后端 `tasks.md`、`INDEX.md` 与代码，得到：**核心模块主功能均已实现**；未完成的分五类——

1. 实机暴露的缺陷与本轮遗留（v0.6.8~v0.6.10 排障链，详见 `d0` 同目录各报告与 backend/tasks.md:1227 起）。
2. 设计过但没做完的功能缺口。
3. 标为「二期/后续迭代」的功能。
4. 工程化欠账（idea §5–§8 明确要求）。
5. idea 提过、设计文档从未覆盖。

另有「文档滞后」一类（功能已做、设计文档未跟上）。用户经两轮多选把五类全部纳入本轮，并逐项挑定了二期功能与工程化项（见 §2、§4）。

**盘点口径**：PRD 只读了范围与待对齐两节；「未实现」多数依据代码关键词检索；以下 5 条已由主会话逐条核实代码：站点只有 `/site/create` 无 delete（`backend/internal/api/sitemgmt/routes.go:56`）、备份任务无 detail 接口（`backend/internal/api/cronback/routes.go:41-62`）、配置变更钩子只有 `OnBindDomainChanged`（`backend/internal/service/panel/confighook.go:19`）、全仓无限流实现、证书扫描未排除工具落地块（sitemgmt/nginxx 内零命中）。

## 1. 本轮范围（用户选定）

### 1.1 实机缺陷修复包（必做）

| # | 需求点 | 模块 | 口径 | 验收要点 |
|---|--------|------|------|---------|
| A1 | nginx include 覆盖检测 | site-mgmt（nginxx 适配层，被 panel-core ACME 与 db-tools 落地共用） | 面板选择配置写入目录前，先识别 nginx 实际加载了哪些目录（主配置 include 链）；被管理的配置目录未被加载时，给出明确提示并回退到已加载的目录 | 定制 nginx.conf（如只有 `conf.d/*.conf`）时，面板写入的站点/落地块配置无需手工改 include 即可生效；站点管理页可见检测结论；既有优先级目录选择行为不回退 |
| A2 | 证书扫描排除工具落地块 | site-mgmt | 存量证书扫描跳过 db-tools 自动落地块文件（`dougong-tools.conf`，listen 2087 的面板证书物化副本） | 证书列表不再出现 `siteId=…dougong-tools.conf#0` 影子行；已产生的影子行升级后不再复发（可删） |
| A3 | 安全入口路径变更钩子 | db-tools + panel-core | panel-core 配置变更钩子增加安全入口路径变更通知；db-tools 收到后重烘焙注入配置中的入口路径烘焙项（gating 回环 URL/signon 回调），无需卸载重装 | 重生成/关闭安全入口后，工具「打开」可直接进入；钩子失败不阻断配置变更（沿 D-20 钩子语义，惰性校正兜底） |
| A4 | db-tools 设计文档补登 + INDEX 重复条目合并 | db-tools | v0.6.8~v0.6.10 已落码但只更新了 API 文档（v1.4 D-24 / v1.5 D-25 / v1.6 D-26）的 7 项修复，补登 PRD、BA/AA/FL、PageSpec admin/readonly；合并 INDEX 中重复的 db-tools 条目；订正 tasks.md 滞后表述（如「后端 v2.3 未落仓」） | 七份文档版本头与更新记录齐备；PageSpec 与前端实际呈现一致（HTTPS 落地地址/提示）；INDEX 每个 `engine-cli check` 11 pass 且 db-tools 仅一条 |

### 1.2 功能缺口包

| # | 需求点 | 模块 | 口径（用户选定/默认） | 验收要点 |
|---|--------|------|------|---------|
| B1 | 站点删除 | site-mgmt | **用户选定：面板创建的站点可删——删除配置文件并重载、证书部署一并解除、网站根目录默认保留（可勾选一起删）；存量导入的站点只「移出管理」不删文件** | 入口在站点详情/列表；删除为强确认（两段警示+输入锁定，沿先例）；存量导入站点界面只提供「移出管理」；删除后列表与 nginx 实况一致 |
| B2 | 备份任务编辑回填 | cron-backup | 新增备份任务 detail 读接口（两角色可看，沿 list 权限）；编辑抽屉按 detail 回填源与目标 | 编辑已有任务不再需要整体重选 |
| B3 | 终端空闲临近到期预告 | terminal | 空闲计时临近上限时在终端内提示（剩余时间），到期前有操作即续期 | 与既有空闲/硬上限语义一致，不新增会话状态 |
| B4 | 文件递归 chmod 选项 | file-manager | chmod 操作增加「应用到目录内全部内容」选项，默认关 | 勾选后递归生效；取消勾选仅作用于当前对象 |
| B5 | 账户页小修 | account-auth | ①用户名失焦查重（新增只读 check 接口）②会话列表 UA 悬浮展示（接口下发 user_agent）③TOTP 绑定时间展示（接口下发 confirmedAt） | 三项在页面可达；readonly 负空间不变 |
| B6 | 会话超时设置 | panel-core | 设置页会话时长可编辑、按人类可读单位换算展示 | 修改后重启生效口径如实标注（配置文件载体，D-10） |
| B7 | mongo-express 凭据变更传播 | db-tools + database-mgmt | 数据库实例密码修改后，工具侧凭据随同刷新（不再依赖升级/重装） | 改密后工具重开即可用新凭据连接 |

### 1.3 二期功能（用户逐项选定 9 项）

| # | 需求点 | 模块 | 口径（默认，用户未否决） | 工作量 |
|---|--------|------|------|------|
| C1 | 备份任务启停开关 | cron-backup | 任务增加启用/停用；停用后不参与调度，手动运行仍可用 | S |
| C2 | MongoDB 备份 | cron-backup + database-mgmt | mongodump 归档到面板备份目录，纳入备份历史与下载；**还原不在本轮** | M |
| C3 | 服务日志 | service-mgmt | 只读查看 systemd 单元最近 N 行 + 实时跟随；两角色可看 | M |
| C4 | 多网卡明细 | monitoring | 监控页按网卡分别展示收发速率 | S |
| C5 | 环境新版本提示 | env-mgmt | 对已装环境提示「有新版本可升」；不自动升级 | S |
| C6 | 应用健康检查 | app-mgmt | 每应用可配 HTTP 健康地址、检查间隔、期望状态码；列表显示健康/异常/未知；不自动重启 | M |
| C7 | 容器内终端 | docker-mgmt | 仅运行中的容器；自动探测 sh/bash；**仅管理员**；沿用终端模块空闲/硬时限/并发上限 | L |
| C8 | HSTS/安全头 | site-mgmt | 按站点开关，一组预设响应头（HSTS、X-Content-Type-Options、X-Frame-Options、Referrer-Policy）；默认关；仅对启用 HTTPS 的站点有意义 | S |
| C9 | firewalld 富规则 | firewall | zone 查看与切换、富规则增删（端口/服务/来源地址）、IP 黑白名单；ufw 侧同步支持 IP 黑白名单 | L |

### 1.4 idea 未覆盖两项

| # | 需求点 | 模块 | 口径（用户选定） |
|---|--------|------|------|
| E1 | API 限流中间件 | panel-core（中间件）+ account-auth | **全局按来源 IP 设较宽阈值；登录、passkey、恢复码等认证接口另设更严阈值；阈值写在配置文件**；内部回环端点（gating/signon verify）豁免 |
| E2 | 终端粘贴大文本确认 | terminal | **超过阈值（行数/字符数，配置文件可调）时弹确认，可勾选「本次会话不再提示」** |

### 1.5 工程化欠账（用户选定 6 项）

| # | 项 | 口径 |
|---|----|------|
| G1 | CI 漏洞扫描 | CI 增加 govulncheck 与 `npm audit` 步骤，高危则失败 |
| G2 | CI 禁 shell 拼接检查 | 把「禁止 shell 字符串拼接执行」（R-08 / G-01）做成 CI 自动检查 |
| G3 | Actions 集成测试 | ubuntu runner 起 nginx/MySQL/Redis，跑安装→启动→站点/数据库/证书实联；systemd 类仍归自建 runner（如实声明） |
| G4 | Playwright 冒烟 | 登录 + 全部侧栏页巡检 + 少量关键读操作；写操作继续用既有端到端脚本 |
| G5 | 发布签名 | **用户选定：Sigstore 无密钥签名**——release.yml 经 GitHub OIDC 身份用 cosign 签名安装包与 sha256sums，校验方式写进 README（release.yml 需开 `id-token: write`） |
| G6 | CONTRIBUTING.md | 开发环境、分支与提交规范、发版流程（引用 docs/RELEASING.md） |

### 1.6 文档同步包（功能已做、文档未跟上）

- panel-core：更新检查版本源（tasks.md:153「未装配」订正）；CLI 扩展命令（rename-user/unbind-domain/disable-2fa/visit-urls 与救援菜单）；配置钩子与内部端点豁免的提供方登记（api-panel-core S-11-01/S-07）。
- env-mgmt：环境配置文件编辑、常用设置、仓库版本列表与切换（v0.6.0 已发布）补登 prd/功能清单/api/PageSpec/tasks。
- site-mgmt：DNS-01 由「二期」改已做；conf.backup 快照清理定稿；待对齐-1~10 状态列回填。
- db-tools：见 A4。
- 聚合层：`function-list.md` 补 passkey/恢复码与环境设置页；`README.md` 功能表补环境管理、数据库工具、项目托管、容器应用、passkey。
- INDEX：db-tools 重复条目合并（见 A4）；项目级行 todo 占位订正；面包屑能力归属 panel-core 的三文档同步；枚举池 mongo_role 行格式订正。

## 2. 明确不做（本轮）

PHP 多版本并存、文件管理回收站自动清理/断点续传/目录打包下载、MySQL 插入行/建表、MongoDB 索引管理、文档站（用户未选）；SELinux 下 php-fpm 临时目录写权限标签（无 RHEL 环境，归 RHEL 实机轮）；以及设计上一贯的不做项：应用商店、在线自升级、多服务器、SQL 工作台、Redis 编辑、镜像构建、K8s、多语言、监控告警、进程操作、MongoDB 备份的还原。

## 3. 决策记录

| 问 | 问题 | 用户选择 |
|----|------|---------|
| Q1 | 五类未完成项哪些纳入本轮 | 全部纳入 |
| Q2 | 二期功能逐项挑 | C1~C9（未选：MySQL 插入行/建表、MongoDB 索引） |
| Q3 | 站点删除 | 做：面板建的站可删，导入的只移出 |
| Q4 | 工程化欠账逐项挑 | G1~G6（未选：文档站） |
| Q5 | API 限流口径 | 全局限流 + 认证接口更严 |
| Q6 | 终端粘贴确认口径 | 超阈值弹确认 |
| Q7 | 发布签名方案 | Sigstore 无密钥签名 |
| Q8 | 安全缺口：入口关闭后带旧前缀的内部校验请求被页面兜底回 200，访问校验被绕过（mongo-express 无会话可达） | 单独发安全补丁 v0.6.11；并升 Go 构建工具链到 1.26.11（已发布，tag 9ce95e3） |
| Q9 | 服务日志对只读角色的可见范围 | 两角色可看；只读角色请求 dougong-app-* 单元被拒（不绕过「应用日志仅管理员」） |
| Q10 | 删除站点时根目录怎么删 | 移入文件管理的回收站（ADR-021） |
| Q11 | 面板取访客地址的可信代理预设 | 默认信任本机回环地址；其余配置文件登记；不内置 CDN 地址段 |
| Q12 | 入口路径变更后工具配置的自动跟随落法 | 回环地址改用不带入口前缀的规范路径；只重写浏览器可见的重认证跳转地址 |
| Q13 | v0.6.0 环境设置页的 5 处产品局限 | 修 4 处（重载失败提示 / 多文件写回回滚 / 只读输入框置只读 / Redis 内存上限提示与校验对齐）+ 配置文件读取大小上限；历史版本回看不做 |
| Q14 | 监控网络合计口径 | 接受新口径（合计 = 所列物理网卡之和）；升级后 24 小时趋势图一次台阶须写进更新说明〔2026-11-30 Gate 1 订正：「台阶」不会出现——分钟缓冲是进程内环形缓冲、不落盘，升级重启即清零（已向代码取证）；口径不变，更新说明改为只写口径变更本身，见 §8.4〕 |
| Q15 | 其余约 30 条设计默认值 | 全部接受（清单见 §8.1） |

**主会话裁定（设计内部口径，非用户明示；用户可随时推翻）**：
- 登录信息变更的进程内契约统一为一版：database-mgmt 提供 `RegisterCredentialChangeSubscriber`，订阅方 `OnInstanceCredentialsChanged(ctx, instanceID int64) error`；惰性校正用 `ReadyInfo.CredentialsUpdatedAt`；废弃连接串指纹。
- 容器内终端：以终端模块的 PtyHandle 形态为准，docker 侧提供 ExecPty 适配；容器「暂停」不结束通道（暂停期间无响应、恢复后可继续，时限照常），target_gone 仅指承载对象被停止或删除〔2026-11-30 收尾订正：以 api-docker-mgmt.md D-22 为准，会话期间被重启同样归 target_gone，见 §8.4〕。
- 模块编码 S-63~S-68 定稿使用情况：批5 S-63~S-66；批1 S-67、S-68；批2 S-70；批3、批4 既有模块内递增；S-69、S-71~S-81 未用。

## 4. 跨模块约束（设计阶段须遵守）

- **nginxx 适配层是三方共用**（site-mgmt 站点配置、panel-core ACME 挑战注入、db-tools 落地块）：include 覆盖检测（A1）的目录选择变更必须同时验证这三条调用链。
- **迁移编号、错误码段、路由注册顺序**由主会话在设计阶段统一预分配，避免并行批次撞号。
- 新增入口（按钮/菜单/路由）须逐个核验「触发→弹窗→Action→端点」接法，确认类按钮不得自带执行（历史缺陷先例）。
- 含表重建的迁移必须带数据测升级；ADD COLUMN 型同样要重放。
- **迁移编号按批次预分配**（设计批次并行，避免 D3 文档撞号；迁移账本按文件名登记，未使用的编号留空不复用）：021 → 批4 cron-backup（backup_job 启停列）；022 → 批3 app-mgmt（app 健康检查配置，表重建沿 010/014/016/017/018 先例）；023 → 批1 site-mgmt 预留（仅当设计确需站点登记表；站点现为 nginx 配置文件投影、无表，默认以文件标记区分「面板创建/存量导入」）；024 → 批5 firewall 预留（仅当确需规则持久化台账）；025 起由主会话预留。account-auth 无迁移（confirmed_at 列已存在，仅接口下发）。
- **错误码**：各批次只在所辖模块的错误码文件内接力（AUTH_/PANEL_/DBT_/SITE_/APP_/TERM_ 等前缀），新增码在批次报告中列出；跨模块公共码（如限流）由批2 定义并在报告中声明。
- **子模块编码（S-xx）按批次预分配**（设计批次并行；续跑时补充，批5 中断前已选定 S-63~S-66）：批5 S-63~S-66（docker 容器内终端 + firewall 新增）；批1 S-67~S-69；批2 S-70~S-73；批3 S-74~S-77；批4 S-78~S-81。用不到的编号不补号、不占用其他号段；主会话在设计汇总时核对全量唯一性。
- **设计执行记录**：2026-11-30 首轮 6 个并行子代理（5 设计批次 + 工程化包）因账户 5 小时使用上限全部中断，中断前已写入 12 份设计文档（面板核心 3 / 监控 5 / docker 3 / 备份 1）；用户指示继续后经原代理续跑（上下文保留），各批先自查已写文件完整性再从中断点继续。
- **工程化包不含设计文档**（CI/签名/贡献指南/Playwright 属仓库基础设施），验收口径以本报告 §1.5 为准。
- 面向用户的文案用自然语言，不出现内部术语（纳管/凭据/落点/回显/幂等等）。
- 各设计文档改动须同步版本头与更新记录小节；INDEX 写回由主会话用脚本完成（引号纪律、CRLF）。

- **迁移号终表**：021 cron-backup（backup_job 启停列）；022 app-mgmt（app 健康检查配置，表重建）；023 site-mgmt（site_exclusion 登记表，纯建表）；024 留空不复用（firewall 无需持久化）；025 db-tools（db_tool.cred_synced_at）；026 file-manager（trash_entry 加 source、source_ref）。

## 5. 待确认（本轮不处理，仅记录）

二进制 <30MB / 常驻 <60MB 目标的实测；宝塔存量机接管验收报告；超大主机（>64 核/>16 盘）缓冲内存估算；批1 范围外发现两项：证书扫描的 nginx -t 调用不带 -c（定制 nginx.conf 时不验到实际加载的配置）、scanSites 每请求导入证书（性能）；代码阶段可选增强：/cron/job/list 响应增加 crontabAvailable 以区分「未安装 crontab」与「无任务」；db-tools 存量用户可见文案「轮换凭据 / 凭据已轮换 / 配置凭据」的术语统一；聚合侧小残留（domain-model 补 panel_app 对象行、聚合 function-list.md 的 docker v1.1 四子模块）；跨文档版本指针在订正升版后的装饰性滞后（头部「输入」行里文档自身演进链的历史版本号为有意保留，契约内容一致）。

## 6. 流水线入口记录

- Profile：`dougong-panel`（栈 go-vue3）；执行注册表取引擎默认（profile 无 `execution:` 覆盖）。
- 能力探测：主会话 ✓；`dynamic-workflows` 技能在列表 ✓；`CreateWorkflow` 工具按名查不到 ✗ → 不提供工作流模式。
- 执行方式：**多代理模式**（用户选定）；Gate WARN 策略：**暂停等用户确认**（用户选定）。
- 阶段计划：**计划 A 用户确认（2026-11-30）**——设计并行、代码按批串行；详见 §7。

## 7. 阶段计划（用户确认：计划 A）

| 阶段 | 范围 | mode（临时，不回写 profile） |
|------|------|------|
| D0 需求澄清 | 本报告 | 会话内（已完成） |
| D1-D4 设计增量 | 5 个批次并行子代理，各自只写本模块文档；聚合文档（function-list/business-arch/domain-model/枚举池/doc-center）与 INDEX 由主会话统一同步。批次划分——**批1 站点类**：site-mgmt（A1/A2/B1/C8 + DNS-01·conf.backup·待对齐状态文档同步）；**批2 面板核心类**：panel-core（A3 钩子侧/B6/E1 中间件/更新检查·CLI 扩展·钩子登记文档同步）+ db-tools（A3 烘焙侧/A4/B7）+ account-auth（B5/E1 认证侧阈值）；**批3 运维观测类**：monitoring（C4）+ service-mgmt（C3）+ env-mgmt（C5 + 环境设置页文档同步）+ app-mgmt（C6）；**批4 数据与终端类**：cron-backup（B2/C1/C2）+ database-mgmt（C2/B7 凭据侧）+ file-manager（B4）+ terminal（B3/E2）；**批5 重型服务类**：docker-mgmt（C7）+ firewall（C9）。跨模块登记（如容器终端复用终端会话上限须在 api-terminal 消费表登记）由批次在报告中提出、主会话转交所属文档 | subagent |
| Gate 1 | 每批次一个只读子代理出报告；主会话汇总判定，非 PASS 暂停 | subagent + 会话内汇总 |
| B/F 代码 | 按批次串行推进、批内后端 ∥ 前端（避免 Go 共享文件冲突）；每批返回后主会话跑编译与测试 | subagent |
| 工程化包 | G1~G6 + 聚合文档同步，单独一个子代理，与上述并行 | subagent |
| Gate 2 | 主会话执行 validation skill（编译门控、规则扫描、契约核对、安全专项） | 会话内 |

## 8. 裁决落实记录（2026-11-30）

### 8.1 用户整体接受的设计默认值（按批次）

- 站点（site-mgmt）：证书扫描修复范围扩大到「面板自有配置从站点列表隐藏」；历史影子行不自动删、证书页可手动删；「移出管理」用迁移 023 登记表；已写错位置的配置只提示不迁移；旧版面板建的站点按文件名规则归类（强确认 + 删除前配置快照兜底）。
- 面板核心（panel-core / db-tools / account-auth）：接口文档版本号按各文档自身规则升主版本；访问频次默认 600 次/分（全局）、20 次/分（认证入口），超限 HTTP 429 + Retry-After；会话时长可设范围 60 秒~30 天，被环境变量接管时界面锁定；工具列表新增两个「待同步」状态字段；不内置 CDN 地址段。
- 运维观测（monitoring / service-mgmt / env-mgmt / app-mgmt）：物理网卡判定按系统设备信息、无物理网卡时回退名称规则；环境页的停止 / 重启 / 升级 / 切换版本补二次确认；环境配置维护不另立模块；新版本检测不自动刷新包索引（缓存 600 秒）；健康检查地址仅限本机、端口不限；健康状态不轮询。
- 数据与终端（cron-backup / database-mgmt / file-manager / terminal）：socket 方式的 MongoDB 实例不支持备份；MongoDB 备份产出单归档；mongodump 用临时密码文件（需 database tools ≥ 100.3）；「不再提示」只对当前终端标签页生效；空闲预告阈值 5 分钟；递归 chmod 上限 5 万条、文件与目录同权限值、部分失败返回汇总；Redis 密码变更也发通知。
- 重型服务（docker-mgmt / firewall）：容器终端与主机终端共用 5 个并发上限；名单默认白名单；同页只开一个终端窗口；firewalld deny → drop、reject → reject；区域切换从严判定；来源地址取不到时一律二次确认。
- 工程化包：新增 CI 检查先保持非阻断，Gate 2 时逐个决定转阻断；第三方依赖漏洞升级放 v0.7 代码阶段；Playwright 巡检拆成独立 CI 任务；更新说明里加发布包校验命令；本轮不做 install.sh 验签与 SECURITY.md。

### 8.2 安全补丁 v0.6.11（已发布，tag 9ce95e3）

- 网关收口（api-panel-core D-P22③，提交 d6bd7f0）：入口关闭（或入口路径为空）时，形如 /{前导段}/dbtool/gate/…、/{前导段}/dbtool/signon/… 的嵌套路径一律标准 404，不得落入页面兜底。端到端回归（真实网关 + 页面兜底夹具）先红后绿；表驱动回归覆盖两种关闭态与不误伤反例，变异检验通过。
- 构建工具链（提交 9ce95e3）：backend/go.mod 由 go 1.26.0 升到 go 1.26.11。govulncheck v1.10.0（漏洞库 2026-11-24）主会话复跑：代码可达漏洞 35 → 8，差值绝大多数为标准库；余下 8 个为第三方依赖（go-jose、lego、docker 客户端、x/crypto/openpgp、gorilla/websocket、x/net），归 v0.7 代码阶段。

### 8.3 工程化包交付时的既有问题（归 v0.7 代码阶段）

- 第三方依赖可达漏洞（升 Go 后仍余 8 个）：x/net v0.59.0 → v0.60.0；go-jose/v4 v4.0.4 → v4.1.4；gorilla/websocket 小升；lego/v4 v4.22.2 → v4.34.0 跨度大，单独评估。
- 前端 npm audit 13 个（严重 2 个在开发依赖：vitest < 3.2.6、vite ≤ 6.4.3），修复为大版本升级，需单独评估回归风险。
- 主机没有 crontab 时 /cron/job/list 返回内部错误（网关 Available() 未映射业务码）。
- frontend/vite.config.ts 开发代理缺 /app 前缀。

### 8.4 收尾一致性订正（2026-11-30，Gate 1 前；主会话裁定）

- 容器内终端的断开归因统一：以 api-docker-mgmt.md D-22 为准——承载对象被停止、重启或删除均归 target_gone（按容器启动时间与会话建立时间比对，相等或取不到时从严归 target_gone）。终端侧只定义归因框架：承载对象已不在运行 → target_gone；仍在运行时是否在会话期间被重启，由承载方经 HostedMeta.ClassifyEnd 判定；复核失败 → network_error。ClassifyEnd 的返回值须为 target_gone / self_close / network_error 之一，取值域外按 network_error 兜底并记日志。涉及 api-terminal.md v1.5、prd-terminal.md v1.4、business-arch-terminal.md v1.4、管理员 PageSpec v1.4；第 3 节「target_gone 仅指承载对象被停止或删除」一句以本条为准。
- api-docker-mgmt.md 的 3.3 权限矩阵与 5.1 对外服务清单补齐 v1.1 的 4 个创建类端点与 v1.2 的 7 个端点（26 → 37），与接口表及管理员 PageSpec 37 个 Action 一致（不升版本）。
- 监控网络合计口径（Q14）的前提订正：Gate 1 复核指出、主会话向代码取证确认——监控分钟缓冲是进程内环形缓冲（backend/internal/service/monitoring/buffer.go），不落盘，升级必然重启面板、缓冲清零，因此不会出现「升级后 24 小时内趋势图一次口径台阶」。口径本身不变；更新说明改为只写口径变更本身：升级后网络速率合计只统计物理网卡，通常低于旧版。模块文档、聚合文档与 INDEX 的相关表述同步改写。
- 监控网络合计口径（Q14）的前提订正：Gate 1 复核指出、主会话向代码取证确认——监控分钟缓冲是进程内环形缓冲（backend/internal/service/monitoring/buffer.go），不落盘，升级必然重启面板、缓冲清零，因此不会出现「升级后 24 小时内趋势图一次口径台阶」。口径本身不变；更新说明改为只写口径变更本身：升级后网络速率合计只统计物理网卡，通常低于旧版。模块文档、聚合文档与 INDEX 的相关表述同步改写。
- 各模块文档中「需入池 / 待入池」类过时表述统一更新为已入池（枚举池 04-business-enum.md 已于聚合同步时增补；历史记录行保留原文并加后续说明）。
- **Gate 1 结论（2026-11-30 ~ 12-01）**：8 份复核报告全部 WARN、FAIL 0，无阻断项；跨模块契约（配置变更钩子、访问频次、凭据变更通知、TerminalSessionHost、TrashIntake、备份网关）逐项或逐字节一致；枚举、错误码、迁移号、子模块编码全局无冲突。WARN 均为过时指针 / 计数 / 状态词与少量设计缺口，订正已全部落盘（升版：api-site-mgmt v3.1、api-env-mgmt v1.8、api-panel-core v3.3、api-account-auth v2.4；其余记「Gate 1 订正（不升版本）」）。
- **Gate 1 订正中的主会话裁定（设计内部口径，已随订正写入文档；需用户知情或可推翻的见下一条）**：
  - site-mgmt：HTTP-01 候选配置文件仅在 include 检测结论为 ok 时限定为已加载文件，partial / unknown 不限定、沿既有择一规则（与 panel-core D-P15 同口径）；「移出管理」的预检与执行守卫统一判据「ssl_cert 命中 acme 证书 storage_path，或 deploy_prev_refs 含本站点键」；coverage.reason 为服务端给出的自然语言原因；SITE_005 的 data 增 unmanaged（建站命中已移出管理的站点时提示并提供「查看已移出的站点」入口）；回收站还原文案补提供方约束（网站根目录不在文件管理管理范围内时需先调整管理范围）。
  - file-manager：面板自有目录清单（PANEL_OWNED_DIRS）在装配期注入 TrashIntake 保护集，不依赖调用方自觉。
  - terminal：粘贴确认弹窗不把回车绑定到「继续粘贴」，仅鼠标点击下发，Esc / 关闭即取消；「本次会话不再提示」只对当前终端标签页生效。
  - account-auth：审计动作码中文释义字典全量覆盖 14 份 API 文档声明的全部动作码与 1 个仅代码声明码（共 170 码）；审计日志页「动作」筛选改为可自由输入（字典作建议项）；会话绝对时长按当前配置对已签发会话设上限——生效到期 = min(签发时算定的到期, 签发时间 + 当前配置时长)，调小后重启即让超时会话失效、调大不延长已签发会话。
  - service-mgmt：只读角色不渲染操作列，经名称列链接进入详情；日志跟随为 2 秒轮询、计入全局访问频次。
  - env-mgmt：rpm 系只读检测命令一律带 --cacheonly（元数据过期标记「缓存可能过期」、不自动刷新，需 RHEL 实机验证）；服务操作须检查 systemd 任务结果（Succeeded=false 按失败处理，超时同码；v0.6.x 丢弃结果为已知缺陷，代码阶段修）；versions[] 每项增相对当前版本的关系字段，切换确认据此写明新旧；保存 Docker 的 daemon.json 前加强确认。
  - app-mgmt：服务操作同样须检查 systemd 任务结果（同源缺陷，代码阶段修）。
  - cron-backup：主机未安装 crontab 时 /cron/job/list 返回空列表（不返回内部错误、不新增错误码）。
  - firewall：「来源地址取不到」定义为「无法归因到具体访客地址」（XFF 缺失或除可信代理外无有效地址，且直连对端为回环 / 面板自身 / 不可路由），此时一律二次确认；FW_004 对 firewalld 为 limit（deny→drop、reject→reject 经富规则支持）。
  - 版本号升幅：additive 的接口 / 字段新增按 MINOR 升（api-env-mgmt、api-app-mgmt 的 6.3 规则据此改写，已发布版本不追溯重编）。
- **待用户确认的事项（WARN 暂停点）**：①保存 Docker 配置后自动重启 Docker 守护进程（未开 live-restore 会中断容器）——维持自动重启 + 强确认，还是改为保存后不自动生效、提示手动重启；②会话时长调小对已登录会话的影响（上条 account-auth 裁定）是否符合预期；③审计字典全量化 + 筛选可输入；④只读角色经服务日志接口可读全部非应用单元的 journal（含面板自身、数据库、SSH 等系统服务），属 Q9「两角色可看」的范围，是否维持。
- **用户确认（2026-12-01，WARN 暂停点）**：四项均按推荐维持——保存 Docker 配置后自动重启 + 保存前强确认；会话时长调小后超出新时长的登录立即失效、调大不延长已签发会话；只读角色除应用单元外可看全部系统服务日志；审计字典全量 170 码 + 「动作」筛选可自由输入。Gate 1 结论：WARN 全部接受，进入代码阶段。
- **用户确认（2026-12-01，Gate 2 暂停点）**：代码阶段 8 轮全部落码；Gate 2 结论 WARN（CRITICAL 0；报告 05-reports/gate2-v07-2026-12-01.md），用户确认接受全部 WARN 并授权发版 v0.7.0——CI 的 noshellcheck 与 govulncheck 转为阻断，npm audit 与 Actions 集成测试暂留非阻断；按主题拆 5 个提交直接进 main，push 后等 CI 变绿再打 tag。需 Linux 实机验证项（真实 docker exec、firewalld / ufw、rpm 缓存过期判据等）如实写入 Gate 2 报告，归服务器升级后验证。
