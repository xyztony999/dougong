# 斗拱面板 服务器安全（server-security）应用架构

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 已定稿（v1.0 初始生成；⚠️A1~A18 为设计默认——**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留，见附录C）**；Gate 1 WARN 修复轮已按 D3/D4 落定结果回填） |
| 最后更新 | 2026-12-26（**Gate 1 WARN 自动修复轮（W-03/W-04 + 默认确认 + 跨模块同步）**：D1/D2 旧未定稿措辞回填为已落定结果（`SEC_001~044`、D-01~D-27、23 审计码、7 项枚举定稿、7 页签、图标 `shield`、`SECURITY_SSH_DEFAULTS`）；附录B.2（B.1~B.5 已同步）、附录C（用户睡前授权自动确认）与附录D 同步；见更新记录）；2026-12-26（v1.0 初始生成：将《斗拱面板 服务器安全（server-security）业务架构》v1.0 的 7 个 L3 按 DDD 四层归类为应用域，18 个 L4 映射为功能子模块——核心业务域 C-18 安全变更任务执行（2 子模块：C-18-01 机制型 / C-18-02 UI 型），支撑业务域 S-103 SSH 安全防护（3）/ S-104 fail2ban 登录防护（4）/ S-105 Linux 系统用户管理（3）/ S-106 用户组与 sudo 授权管理（2）/ S-107 安全基线巡检（2）/ S-108 系统安全更新（2）；共 18 个功能子模块（UI 型 17、机制型 1）；标注用户类型与调用关系；附录A 机制型映射、附录B 跨模块契约/边界/口径、附录C 待复核清单、附录D 关键设计口径（SSH 受管项与公钥 / fail2ban / 系统用户与 sudoers / 巡检项 / 安全更新 / 持久化与权限审计）） |

## 第一部分：文档概述

### 1.1 背景与目标

将《斗拱面板 服务器安全（server-security）业务架构》（business-arch-server-security.md v1.0）的 7 个 L3 关键业务按 DDD 四层归类为应用域，组织为功能模块/功能子模块，标注涉及用户类型与模块间调用关系，作为 PRD（D2）、API 设计（D3）与交互设计（D4）的功能组织依据。server-security 模块的定位（D0 澄清 d0-clarification-server-security-2026-12-26.md Q1~Q8）：同机 Linux 服务器的 SSH 安全防护（12 个受管安全项结构化编辑 + drop-in 优先写入/校验回滚/防锁死 + `authorized_keys` 公钥管理）、fail2ban 登录防护（sshd jail 参数、封禁列表与解封、状态与日志、安装与启停）、Linux 系统用户与权限（用户/组/sudoers.d/密码）、安全基线巡检与一键修复、系统安全更新（apt/dnf，不自动重启）。SSH 配置解析与写回、系统用户与组命令、sudoers 校验、巡检扫描为领域规则与适配层能力，承载于 S-103~S-108；`fail2ban 安装` 与 `安全更新安装` 两类耗时安装经环境管理的系统包通道执行，由核心业务域 C-18 的安全变更任务台账受理与跟踪。

DDD 归类结论（依据 d1 分册归类原则逐条判定）：

- **核心业务域**：安全变更任务执行（C-18）——承载 `security_task` 聚合根候选与任务状态机 `pending → running → succeeded / failed`（终态不可逆，重新发起 = 新任务；全机同一时刻至多一个在途任务互斥；面板重启时在途任务如实置 failed 并标注中断；任务记录保留输出尾部、失败原因与结果摘要），是 fail2ban 安装与系统安全更新安装两类耗时变更的执行主链：任务受理 → 后备执行（经 env-mgmt 系统包通道）→ 终态与审计，产生任务编号与台账——满足原则一（状态机 + 聚合根候选 + 主链变更动作 + 产生任务编号），与 env-mgmt C-14（`env_install_task` / `env_package_task`）、db-tools C-15（`tool_deploy_task`）、app-mgmt C-16（`app_task`）、migration C-17（`migration_task`）同构判定；
- **支撑业务域**：6 个 L3 归入此层——SSH 安全防护（含 drop-in 优先写入与 `sshd -t` 校验失败自动回滚、生效值复核、防锁死检查、公钥权限纪律等本领域特有业务规则，写操作即时同步执行、无独立状态机）、fail2ban 登录防护（sshd jail 5 参数边界、jail.d 落点、`fail2ban-client -t` 校验、解封语义；无独立状态机）、Linux 系统用户管理（普通用户 UID 范围、root/系统账号保护、`/etc/shells` 白名单、密码 stdin 传递与不落日志不回显、附加信息读取；无独立状态机）、用户组与 sudo 授权管理（非系统组边界、面板管理文件标记与命名、`visudo -cf` / `visudo -c` 校验回滚；无独立状态机）、安全基线巡检（12 项判定口径、状态分级、可修复范围与复扫；无状态机，实时只读投影）、系统安全更新（apt/dnf 安全更新口径、索引刷新边界、强确认与不自动重启；任务状态机归 C-18 复用）——六者均含本领域特有业务规则、支撑登录防护与加固主链，但本身无独立生命周期状态机，故不入核心业务域；
- **基础数据域**：本模块无基础数据 L3——SSH 受管键集（12 项）、巡检项清单（12 项）、参数范围与命令白名单均为编译期常量，随 S-103 / S-107 等承载；系统用户/用户组/sshd 配置/fail2ban 配置/系统包实况均为系统事实源或运行时投影，不构成独立基础数据 L3（与 env-mgmt、firewall 同判）；
- **平台支撑域**：本模块无零业务语义的纯技术 L3——命令执行与文件读写的发行版差异由适配层隔离，systemd 通道复用 service-mgmt 既有 `SysdGateway` / `JournalGateway` 共享适配层，包管理器通道由 env-mgmt 系统包通道 OHS 提供，防火墙端口放行查询由 firewall 只读 OHS 提供；本模块的写入纪律、防锁死、权限与脱敏规则均含本产品特有业务语义，承载于 C-18 与 S-103~S-108。

> **聚合根说明**：`security_task`（安全变更任务）为本模块唯一聚合根候选（状态机 + 全机单在途互斥 + 输出尾部 + 审计单据）；持久化口径（新表结构与迁移号 050）归 D2 领域建模落定与 D3 表结构定稿（本 D1 默认迁移 050，纯建表、无种子行）。其余均为系统实况/配置文件事实源与实时投影：SSH 配置（`/etc/ssh/sshd_config` + drop-in）、`authorized_keys`、`/etc/fail2ban/jail.d/*.local`、`/etc/passwd` / `/etc/group` / `/etc/shadow`、`/etc/sudoers.d/*`、系统包索引/已装包，零面板台账；写回前备份为文件事实源（`{面板数据目录}/security-backup/`）；巡检结果为实时只读投影（不落库、无历史）；任务之外零持久化（D2 确认）。

> **模块编码衔接说明**（编码规则的跨模块执行口径）：功能模块编码全局唯一，承接既有占用——account-auth C-01~C-03/S-01~S-05/S-91、panel-core S-06~S-12/S-70、monitoring S-13~S-16/S-82、service-mgmt C-04~C-05/S-17~S-18、file-manager C-06/S-19~S-25/S-84、site-mgmt C-07~C-10/S-26~S-30/S-67~S-68/S-83/S-85~S-86、database-mgmt S-31~S-37/S-55~S-57、terminal C-11/S-38~S-41、firewall S-42~S-44/S-64~S-66/S-87~S-90、docker-mgmt C-12/S-45~S-50/S-62~S-63、cron-backup C-13/S-51~S-52、env-mgmt C-14/S-53~S-54、db-tools C-15/S-58~S-59、app-mgmt C-16/S-60~S-61、migration C-17/S-92~S-95、help S-96~S-102/D-01~D-02（S-55 为 database-mgmt MongoDB 模块）。本模块核心业务域模块编为 **C-18**（承接 C-17 之后），支撑业务域模块自 **S-103** 起编至 **S-108**（SSH 安全防护 S-103 / fail2ban 登录防护 S-104 / Linux 系统用户管理 S-105 / 用户组与 sudo 授权管理 S-106 / 安全基线巡检 S-107 / 系统安全更新 S-108，承接 S-102 之后并满足 D0 约束「新模块子模块编码自 S-103 起顺延」）；后续新模块支撑业务域 S 编码自 **S-109** 起顺延、核心业务域 C 自 **C-19** 起、基础数据域 D 自 **D-03** 起（依据「新模块在域内最大序号后递增」；用不到的编码不补号、不复用）。迁移号自 **050** 起（当前 `backend/internal/store/migrations/` 最大编号 049）。

> **L4 组织模式判定**（d1 分册 Step 1 自动判定）：7 个 L3 的 L4 均为 **standard 模式**——各 L4 相互独立可分别操作，无「开始→结束」时序引导流程；每个 L4 一一映射为一个功能子模块（共 18 个；其中 UI 型 17 个、机制型 1 个〔C-18-01〕）。

### 1.2 文档定位

| 定位 | 说明 |
|------|------|
| 本文档做什么 | 将业务架构映射为应用域、功能模块、功能子模块的层级结构，标注用户类型、模块间调用关系及应用域分层 |
| 本文档不做什么 | 不涉及具体功能点描述、不涉及系统详细设计、不涉及技术实现和部署方案 |

### 1.3 范围

| 范围 | 值 |
|------|-----|
| 业务域 | 服务器安全（server-security） |
| 应用域 | 核心业务域（安全变更任务执行）、支撑业务域（SSH 安全防护、fail2ban 登录防护、Linux 系统用户管理、用户组与 sudo 授权管理、安全基线巡检、系统安全更新） |
| 用户类型 | 管理员（admin）、只读用户（readonly） |

> 用户类型语义（与既有模块应用架构一致）：**管理员（admin）**——全部安全配置与变更操作（SSH 安全项编辑、公钥增删与权限修正、fail2ban 安装/启停/参数/解封、系统用户/组/sudoers/密码、巡检项一键修复、安全更新安装与索引刷新）与全部只读查看；**只读用户（readonly）**——按 ADR-018「全模块可查看」：查看 SSH 安全配置与公钥（仅类型/指纹/注释）、fail2ban 状态/日志/封禁列表/jail 参数、系统用户/组/sudo 授权（敏感字段脱敏）、基线巡检结果、安全更新列表与安全任务记录；禁一切变更（全部写入口为负空间且服务端拒绝）；敏感数据（口令哈希、私钥、公钥原文、密码）对两角色均不返回。**无访客面**：本模块全部功能位于登录会话之后，访客不可访问（未登录由既有路由守卫导向 `/login`），不设访客章节；系统级 CLI 不新增子命令（⚠️A17）。

## 第二部分：应用架构

> 本章按应用域逐层描述功能模块与功能子模块。每个应用域有其概述，每个功能模块/子模块有功能说明及涉及用户类型。

### 本架构概览

应用架构按 DDD 四层聚为两个应用域：

- **核心业务域**承载安全变更任务的受理、后台执行与台账：安全变更任务执行（C-18）维护 `security_task` 状态机（pending → running → succeeded / failed；全机至多一个在途任务互斥；重启恢复），受理来自 fail2ban 安装（S-104-01）与安全更新安装（S-108-02）的两类异步任务，经环境管理的系统包通道执行并保留输出尾部与失败原因；
- **支撑业务域**承载三类入口安全与账号/巡检/更新治理：SSH 安全防护（S-103：识别与生效配置查看 → 安全项结构化编辑〔写回管线与防锁死〕→ 访问公钥管理）、fail2ban 登录防护（S-104：安装与启停、sshd jail 参数、封禁列表与解封、运行状态与日志）、Linux 系统用户管理（S-105：查看 → 创建删除 → 锁定解锁与密码重置）、用户组与 sudo 授权管理（S-106：用户组维护、sudoers.d 授权项）、安全基线巡检（S-107：12 项只读扫描、可修复项一键修复）、系统安全更新（S-108：安全更新检查与列表、强确认异步安装）。

调用关系总脉络：SSH 环境识别与生效配置查看（S-103-01）产出 sshd 安装/运行状态、主配置与 drop-in 关系、受管安全项生效值与原文字段，是 SSH 安全项结构化编辑（S-103-02）、公钥管理与巡检的输入；SSH 安全项结构化编辑（S-103-02）保存时经 firewall 只读端口放行查询 OHS 与面板监听端口只读做防锁死检查，经 service-mgmt `SysdGateway` 做 reload/重启，统一走「备份 → 原子写 → `sshd -t` → 失败回滚 → reload → `sshd -T` 复核」；SSH 访问公钥管理（S-103-03）以系统用户实况为可管理对象来源，校验并修正 `.ssh`/`authorized_keys` 权限；fail2ban 安装与启停（S-104-01）在未安装时向 C-18-01 提交 `fail2ban_install` 任务（经 env-mgmt 系统包通道安装），启停/重启/自启经 `SysdGateway`；sshd jail 参数配置（S-104-02）写 `jail.d/99-dougong-sshd.local` 并 `fail2ban-client -t` 校验、失败回滚、重启生效；封禁列表查看与解封（S-104-03）与运行状态与日志查看（S-104-04）消费 `fail2ban-client` 与白名单日志 / `JournalGateway`；系统用户列表与详情查看（S-105-01）读取系统账号文件实况并汇总 sudo 来源、公钥指纹摘要与登录信息，供用户创建删除（S-105-02）与锁定解锁密码重置（S-105-03）作为对象依据；用户组查看与维护（S-106-01）与 sudoers.d 授权项管理（S-106-02，`visudo -cf` / `visudo -c` 校验回滚）构成授权治理线；安全基线巡检扫描（S-107-01）汇总 S-103-01 / S-103-03 / S-104-04 / S-105-01 / S-108-01 / firewall 只读 OHS 的结论产出 12 项巡检结果，巡检项一键修复（S-107-02）复用 S-103-02 / S-103-03 / S-104-02 / `SysdGateway` 写回并复扫；安全更新检查与列表（S-108-01）经 env-mgmt 系统包通道读取可升级包并判定安全更新，安全更新安装（S-108-02）向 C-18-01 提交 `security_update_install` 任务，C-18-02（安全变更任务跟踪）统一呈现两类任务进度与结果。全部变更类操作经 account-auth 审计契约留痕（R-03，不含敏感值），全部面板接口位于登录会话之后并受 `security.view` / `security.manage` 细粒度权限与只读边界管控（account-auth S-03 / S-03-04）。跨模块契约、模块边界与 D1 设计口径详见附录B，关键设计口径细则见附录D。

### 应用域分层

> 按 DDD 战略设计，将应用域归入不同分层，决定后续详细设计的建模深度和投入策略。AA 应用域严格按照 DDD 四层划分，每个 BA L3 按 L3→DDD 四层归类原则归入对应分层。

| 分层 | 说明 | 包含功能模块 |
|------|------|-------------|
| 核心业务域 | 承载核心业务价值，有状态机和聚合根，深度建模 | 安全变更任务执行（C-18） |
| 支撑业务域 | 为核心业务提供必要的业务支撑能力，包含业务规则，独立上下文 | SSH 安全防护（S-103）、fail2ban 登录防护（S-104）、Linux 系统用户管理（S-105）、用户组与 sudo 授权管理（S-106）、安全基线巡检（S-107）、系统安全更新（S-108） |
| 基础数据域 | 系统级引用数据，无业务状态机，薄适配 | —（本模块无；SSH 受管键集与巡检项清单为编译期常量随 S-103 / S-107 承载，系统实况均为运行时投影或系统文件事实源，不构成独立基础数据 L3） |
| 平台支撑域 | 纯技术能力，零业务语义，可复用 | —（本模块无；命令执行与文件读写适配为后端实现细节，systemd / 包管理器 / 防火墙通道复用既有共享适配层与提供方 OHS，业务规则承载于 C-18 与 S-103~S-108） |

### 2.1 核心业务域

**应用域概述**：承载安全变更任务的异步执行与台账：受理 fail2ban 安装与系统安全更新安装两类耗时任务，后台经环境管理的系统包通道执行，维护 `security_task` 状态机（pending → running → succeeded / failed）、全机单在途互斥与重启恢复，保留输出尾部、失败原因与结果摘要供排障与结果确认；任务的受理与终态写审计（R-03）。服务的用户群体：管理员（admin）发起任务并查看结果；只读用户（readonly）可查看任务列表与详情（ADR-018，无发起入口）。

#### 2.1.1 安全变更任务执行（C-18）

**功能说明**：安全变更任务（`security_task`）的受理、后台执行、状态机、互斥与任务台账：动作 `fail2ban_install`（fail2ban 安装）与 `security_update_install`（系统安全更新安装）；状态 pending → running → succeeded / failed（终态不可逆，重新发起 = 新任务）；全机同一时刻至多一个在途任务（部分唯一索引互斥）；面板重启时在途任务如实置 failed 并标注中断；任务详情保留输出尾部（脱敏限长）、失败原因与结果摘要（已安装/失败包、重启需求提示）；任务受理与终态写审计；不做任务取消。本模块为异步安全变更的执行底座，由 S-104-01 与 S-108-02 触发（C-18-01 为机制型，C-18-02 为 UI 型）。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（任务列表与详情两角色可看，无发起入口） - [ ] 访客（未认证操作者）

##### 2.1.1.1 安全变更任务受理与执行（C-18-01）

**功能说明**：机制型子模块（无独立菜单入口，随 S-104-01 / S-108-02 的提交自动触发）：受理 `fail2ban_install` 与 `security_update_install` 两类任务——校验前置（系统包通道可用、包名合法且在允许清单内、互斥判定：存在 pending / running 任务时拒绝并提示在途任务）→ 写入 `security_task`（pending，迁移 050）→ 后台 worker 执行（running）→ 经 env-mgmt 系统包通道安装（apt/dnf 参数数组、非交互、独立上下文，不随请求取消）→ 记录结果摘要与输出尾部（限长脱敏）→ 终态（succeeded / failed）并写审计；面板重启恢复时把 pending / running 任务如实置 failed 并标注中断；不自动重启系统或服务；不做任务取消（⚠️A13）。任务列表与详情经 C-18-02 呈现。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（系统内部机制，任务结果经 C-18-02 呈现） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| fail2ban 安装与启停（S-104-01） | 宿主之一：未安装时提交 `fail2ban_install` 任务 |
| 安全更新安装（S-108-02） | 宿主之二：强确认后提交 `security_update_install` 任务（包清单来自 S-108-01） |
| 系统包通道 OHS（env-mgmt 提供，B.5 已同步） | 后台执行实际安装/升级（apt 非交互 + `--force-confdef --force-confold`；dnf `-y`；包名白名单；参数数组 R-08） |
| 安全变更任务跟踪（C-18-02） | 任务状态、输出尾部、失败原因与结果摘要的统一呈现数据源 |
| 审计记录（account-auth S-04） | 任务受理与终态写审计（R-03；object_type=security_task，不含敏感值） |
| 系统包通道可用性探测（env-mgmt，B.5） | 受理前校验通道可用（不可用如实拒绝并提示） |

##### 2.1.1.2 安全变更任务跟踪（C-18-02）

**功能说明**：安全变更任务的观测面：任务列表（动作、状态 pending / running / succeeded / failed、发起人、时间、包数量、结果摘要）+ 任务详情（逐项/逐包结果、输出尾部、失败原因、重启需求提示、时间线）；存在在途任务时提示互斥；面板重启后中断任务如实显示为失败并标注中断；两角色可看，只读无发起入口（ADR-018）。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（ADR-018 全可看，无变更入口） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 安全变更任务受理与执行（C-18-01） | 读取安全任务记录（列表/详情，输出尾部与结果摘要） |
| fail2ban 安装与启停（S-104-01）/ 安全更新安装（S-108-02） | 任务终态后由宿主页面刷新实况（服务状态 / 剩余安全更新） |
| 审计记录（account-auth S-04） | 任务终态结果已由 C-18-01 留痕；查看不写审计 |

### 2.2 支撑业务域

**应用域概述**：承载服务器安全的三类治理能力：「入口防线」（SSH 安全防护 S-103 与 fail2ban 登录防护 S-104）、「身份与授权」（Linux 系统用户管理 S-105、用户组与 sudo 授权管理 S-106）与「巡检与补丁」（安全基线巡检 S-107、系统安全更新 S-108）。服务的用户群体：管理员（admin）执行全部配置与变更（强确认 + 审计）；只读用户（readonly）同等查看只读视图（敏感字段脱敏，写入口隐藏且服务端拒绝，ADR-018）。

#### 2.2.1 SSH 安全防护（S-103）

**功能说明**：SSH 服务端安全配置与访问公钥的治理：识别 sshd 安装/运行状态，解析主配置与 `Include` 覆盖，读取 `sshd -T` 生效值与只读原文；对 12 个受管安全项做结构化编辑（drop-in 优先、备份→`sshd -t` 校验→失败回滚→reload→生效值复核，防锁死检查与强确认）；管理 root 与普通登录用户的 `authorized_keys` 公钥（类型/指纹/注释、粘贴添加、删除、权限校验修正）。⚠️A2 / ⚠️A3 / ⚠️A4 / ⚠️A5。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看生效配置、只读原文与公钥列表；无写入口） - [ ] 访客（未认证操作者）

##### 2.2.1.1 SSH 环境识别与生效配置查看（S-103-01）

**功能说明**：探测 sshd 是否安装（二进制存在性）、sshd 服务单元（自动解析 `sshd.service` / `ssh.service`，⚠️A18）的运行与开机自启状态、版本；解析 `/etc/ssh/sshd_config` 的 `Include` 指令与 drop-in 目录（如 `/etc/ssh/sshd_config.d/*.conf`）及排序，判定本模块 drop-in 是否可生效；读取 `sshd -T` 输出中 12 个受管安全项的生效值（缺失按 sshd 默认语义呈现）；提供主配置与已包含 drop-in 文件的只读原文（白名单路径、单文件大小上限、读取失败如实呈现）；平台不支持或 sshd 未安装时返回 `supported=false` / 明确原因。只读，不修改任何文件。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| sshd 命令适配（`sshd -t` / `sshd -T` / 版本探测，参数数组 R-08） | 读取安装态、版本、`sshd -T` 生效值；解析主配置与 drop-in |
| service-mgmt `SysdGateway.GetUnit`（共享适配层，B.4） | 读取 sshd 服务单元运行态与自启态（`sshd.service` / `ssh.service`） |
| 白名单文件读取（`/etc/ssh/sshd_config` 与已包含 drop-in） | 只读原文查看（大小上限与路径校验） |
| SSH 安全项结构化编辑（S-103-02） | 编辑前基线（生效值、Include 关系与当前 drop-in 状态）来源 |
| 安全基线巡检扫描（S-107-01） | 巡检读取 SSH 生效配置作为判定证据 |
| 审计记录（account-auth S-04） | 只读，不写审计 |

##### 2.2.1.2 SSH 安全项结构化编辑（S-103-02）

**功能说明**：对 12 个受管安全项（⚠️A2，清单见附录D.1）做结构化编辑：优先写 drop-in `/etc/ssh/sshd_config.d/00-dougong.conf`（检测主配置 `Include` 覆盖与该文件排序；写入后以 `sshd -T` 复核生效值，若被其他文件抢占则回滚并报错）；主配置无 `Include` 或该目录未被加载时回退为主配置受控块（`# BEGIN dougong managed` / `# END dougong managed`，保留其余行原样）；保存统一走写回管线：改前备份到 `{面板数据目录}/security-backup/sshd/<时间戳>/`（每文件保留最近 20 份）→ 临时文件原子写 → `sshd -t` 校验 → 失败自动恢复备份并报错 → reload（优先 `ReloadUnit`，不支持/失败回退 `RestartUnit`）→ `sshd -T` 生效值复核 → 服务状态确认；reload/重启失败自动回滚并重新加载原配置（⚠️A3）。防锁死（⚠️A4）：新端口 1~65535、检查占用与面板监听端口冲突；只读检查防火墙是否放行新端口（firewall OHS）与 SELinux 端口标签（enforcing 时提示 `semanage` 命令，不自动修改）；不自动增删防火墙规则；改端口 / 关闭密码登录 / 关闭公钥登录 / 关闭 root 登录 / 允许空口令须强确认（`confirmDanger` 两步强确认，D4 定稿）并提示当前 SSH 活跃会话；硬拒绝 `PasswordAuthentication=no` 且 `PubkeyAuthentication=no`；关闭密码登录且未检测到任何可用公钥时强警示并要求显式确认；不自动断开当前会话。写操作互斥、幂等（目标值已生效则不改写不重载）、写审计。

**涉及用户类型**：- [✓] 管理员（admin） - [ ] 只读用户（readonly）（只读查看由 S-103-01 承载） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| SSH 环境识别与生效配置查看（S-103-01） | 以 sshd 安装态、Include 关系、当前生效值与 drop-in 状态为编辑基线 |
| firewall 端口放行查询 OHS（只读，B.3 已同步） | 改端口前查询新端口当前是否被防火墙放行（仅提示与强确认，不修改规则） |
| 面板监听端口只读（panel-core `internal/config`，B.2） | 校验新端口不得等于面板监听端口 |
| service-mgmt `SysdGateway`（`ReloadUnit` 扩展 + 既有 `RestartUnit` / `GetUnit`，B.4） | reload 优先、失败回退 restart、保存后服务状态确认 |
| 文件写回管线（白名单路径 + 备份 + 原子写 + 校验 + 回滚，⚠️A3 / ⚠️A16） | 写 drop-in 或主配置受控块；备份保留最近 20 份 |
| SELinux 端口标签只读检测（`getenforce` / `semanage port -l`，尽力而为，参数数组 R-08） | enforcing 且新端口无 ssh_port_t 标签时提示建议命令，不自动修改 |
| SSH 访问公钥管理（S-103-03） | 关闭密码登录前读取是否存在可用公钥（无公钥时强警示） |
| 巡检项一键修复（S-107-02） | 可修复项复用本子模块写回管线（`root_ssh_login` / `password_auth_enabled` / `permit_empty_passwords`） |
| 审计记录（account-auth S-04） | 每次保存成功/回滚写审计（R-03；detail 含变更键与新值，不含敏感值） |

##### 2.2.1.3 SSH 访问公钥管理（S-103-03）

**功能说明**：管理 root 与普通登录用户（UID ≥ 1000 且 < 65534，⚠️A5）的 `~/.ssh/authorized_keys`：列表返回每个公钥的类型、SHA256 指纹与注释（不返回公钥原文、永不接触私钥）；粘贴添加单行纯公钥（类型白名单、拒绝 options 与证书、同指纹重复拒绝、保留原文件内容并确保换行）；按指纹删除公钥；权限校验与修正（`.ssh` 700、`authorized_keys` 600、属主为对应用户；发现符号链接拒绝并在巡检中提示需人工）；home 取自 `/etc/passwd`，白名单根 + EvalSymlinks 防路径穿越；写入前备份到 `security-backup/ssh/`；不做密钥对生成、私钥托管/导出、文件导入；写操作强确认并写审计。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（仅查看公钥类型/指纹/注释；无写入口） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 系统用户列表与详情查看（S-105-01） | 可管理对象来源（root 与普通登录用户的 home、UID、属主/属组） |
| 公钥解析与校验（`ssh-keygen -lf` 或等价纯 Go 解析，参数数组 R-08） | 校验公钥格式、计算 SHA256 指纹、判重 |
| 文件写回管线（白名单路径 + 备份 + 原子写 + 校验 + 回滚，⚠️A5 / ⚠️A16） | 添加/删除 `authorized_keys` 行与权限修正 |
| 安全基线巡检扫描（S-107-01） | `authorized_keys_permission` 巡检项复用本子模块的权限检查结论 |
| SSH 安全项结构化编辑（S-103-02） | 关闭密码登录前提供"是否存在可用公钥"判定 |
| 巡检项一键修复（S-107-02） | `authorized_keys_permission` 一键修复复用权限修正通道 |
| 审计记录（account-auth S-04） | 添加/删除/权限修正写审计（R-03；仅记录用户、指纹、类型、注释，不含公钥原文） |

#### 2.2.2 fail2ban 登录防护（S-104）

**功能说明**：以 fail2ban 的 sshd jail 为基础提供登录暴力破解防护：探测安装与运行状态，未安装时经环境管理的系统包通道安装（异步任务）、启停/自启经服务管理通道；查看与修改 sshd jail 的 5 个参数（enabled / maxretry / findtime / bantime / ignoreip），改前备份、`fail2ban-client -t` 校验失败回滚、重启生效；查看封禁列表并解封 sshd jail 的 IP；查看运行状态、全部 jail 只读概览与日志尾部。不做自定义 filter / jail 编辑，不编辑其他 jail 配置。⚠️A6 / ⚠️A7。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看状态、日志、封禁列表与 jail 参数；无写入口） - [ ] 访客（未认证操作者）

##### 2.2.2.1 fail2ban 安装与启停（S-104-01）

**功能说明**：探测 fail2ban 是否安装（`fail2ban-client` 可执行 + 服务单元存在）与运行状态；未安装时提交 `fail2ban_install` 安全变更任务（经 env-mgmt 系统包通道安装；不代配第三方软件源，RHEL 系需已启用 EPEL，否则任务失败并如实给出原因与提示）；已安装后可启动/停止/重启/（取消）开机自启（经 service-mgmt `SysdGateway`，操作 `fail2ban.service`）；展示安装与运行状态；安装成功后不自动改写 jail 参数（仅提示可在 sshd jail 参数配置中启用）；写操作强确认并写审计（⚠️A7）。

**涉及用户类型**：- [✓] 管理员（admin） - [ ] 只读用户（readonly）（安装态与运行态由 S-104-04 只读呈现） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 安全变更任务受理与执行（C-18-01） | 未安装时提交 `fail2ban_install` 任务并读取任务结果 |
| 系统包通道 OHS（env-mgmt，B.5 已同步） | 安装 `fail2ban` 包；查询 `fail2ban` 已装态 |
| service-mgmt `SysdGateway`（共享适配层，B.4） | `fail2ban.service` 启动/停止/重启/启用/禁用与状态查询（GetUnit） |
| 运行状态与日志查看（S-104-04） | 安装/启停后状态刷新与展示 |
| 审计记录（account-auth S-04） | 安装任务由 C-18-01 留痕；启停/重启/自启变更写审计（R-03） |

##### 2.2.2.2 sshd jail 参数配置（S-104-02）

**功能说明**：查看并修改 sshd jail 的 5 个防护参数：`enabled`（开关）、`maxretry`（1~20）、`findtime`（60~31536000 秒）、`bantime`（60~31536000 秒）、`ignoreip`（空白分隔 IP/CIDR，≤64 项，合法地址校验）（⚠️A6）；参数当前值优先从受管落点 `/etc/fail2ban/jail.d/99-dougong-sshd.local` 读取，缺失项按 fail2ban 默认配置/实况呈现（读取口径按 server-security-api.md §4.3 定稿）；保存走写回管线：改前备份到 `security-backup/fail2ban/<时间戳>/` → 临时文件原子写 `[sshd]` 段受管键 → `fail2ban-client -t` 配置校验 → 失败自动恢复备份并报错 → 重启 `fail2ban.service`（SysdGateway.RestartUnit）→ 状态确认；需 fail2ban 已安装（未安装时拒绝并提示先安装）；不做自定义 filter / 自定义 jail 文件编辑，不编辑其他 jail 配置；写操作强确认并写审计。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看当前 sshd jail 参数；无写入口） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 运行状态与日志查看（S-104-04） | 读取 fail2ban 安装态与 sshd jail 启用状态作为前置 |
| file 写回管线（白名单路径 + 备份 + 原子写 + 校验 + 回滚，⚠️A6 / ⚠️A16） | 写 `/etc/fail2ban/jail.d/99-dougong-sshd.local` 的 `[sshd]` 段 |
| `fail2ban-client -t` 命令适配（参数数组 R-08） | 配置校验；失败回滚 |
| service-mgmt `SysdGateway.RestartUnit`（B.4） | 配置生效重启 `fail2ban.service` |
| 安全基线巡检扫描（S-107-01）/ 巡检项一键修复（S-107-02） | 巡检读取 sshd jail 启用状态；`fail2ban_status` 一键修复复用本子模块启用 sshd jail |
| 审计记录（account-auth S-04） | 保存成功/回滚写审计（R-03；detail 含参数名与新值） |

##### 2.2.2.3 封禁列表查看与解封（S-104-03）

**功能说明**：查看 sshd jail 当前封禁的 IP 列表（经 `fail2ban-client status sshd` 解析封禁 IP 与计数）与其他 jail 的只读概览（`fail2ban-client status` 列出的 jail 名称、启用状态、当前封禁数量）；对 sshd jail 的指定 IP 执行解封（`fail2ban-client set sshd unbanip <ip>`；校验 IP 格式合法且当前处于封禁状态，否则如实报错）；不提供手动加封，不解封其他 jail；写操作强确认并写审计（⚠️A6）。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看封禁列表与 jail 概览；无解封入口） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| `fail2ban-client` 命令适配（`status` / `set sshd unbanip`，参数数组 R-08） | 读取封禁列表与 jail 概览；执行解封 |
| 运行状态与日志查看（S-104-04） | 前置：fail2ban 运行态；解封后状态刷新 |
| 审计记录（account-auth S-04） | 解封成功写审计（R-03；含 jail 名与被解封 IP） |

##### 2.2.2.4 运行状态与日志查看（S-104-04）

**功能说明**：查看 fail2ban 安装与运行状态（经 `SysdGateway.GetUnit` 与 `fail2ban-client --version`）、全部 jail 列表与计数（只读）；查看 fail2ban 日志尾部（优先读白名单日志文件 `/var/log/fail2ban.log` 最近 ≤200 行；不可读时经 service-mgmt `JournalGateway` 按 `fail2ban.service` 读取，⚠️A7）；只读，不修改配置。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| service-mgmt `SysdGateway.GetUnit` / `JournalGateway`（共享适配层，B.4） | 读取 `fail2ban.service` 运行态/自启态；日志文件不可读时按 unit 读取 journal 日志 |
| `fail2ban-client` 命令适配（`--version` / `status`，参数数组 R-08） | 版本与 jail 列表/计数 |
| 白名单日志读取（`/var/log/fail2ban.log`） | 读取日志尾部（≤200 行） |
| 安全基线巡检扫描（S-107-01） | 巡检 `fail2ban_status` 项复用安装/运行/sshd jail 状态结论 |
| 审计记录（account-auth S-04） | 只读，不写审计 |

#### 2.2.3 Linux 系统用户管理（S-105）

**功能说明**：Linux 系统用户的查看与普通登录用户生命周期管理：用户列表与详情（UID/GID、家目录、登录 shell、锁定/空口令状态、所属组、sudo 来源、SSH 公钥指纹摘要、登录会话/最后登录尽力而为；不含口令哈希）；创建普通登录用户（家目录、登录 shell、主组/附加组）；删除普通登录用户（默认保留家目录）；锁定/解锁；重置密码（标准输入、不落日志/不回显/不落库）；root 与系统账号保护。⚠️A8。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看用户列表与详情，敏感字段脱敏；无写入口） - [ ] 访客（未认证操作者）

##### 2.2.3.1 系统用户列表与详情查看（S-105-01）

**功能说明**：读取系统账号文件实况（`/etc/passwd`、`/etc/group`、`/etc/shadow` 仅派生布尔、`/etc/shells`）列出系统用户：用户名、UID、GID、家目录、登录 shell、锁定状态、是否空口令/已设密码（仅派生布尔，不返回哈希）、所属组（主组 + 附加组）、sudo 授权来源摘要（来自 sudoers 文件只读解析）、SSH 公钥数量与指纹摘要（复用 S-103-03 数据）、当前登录会话与最后登录时间（`who` / `lastlog` 等尽力而为，读取失败如实为空）、是否普通登录用户/系统账号标识；支持关键字搜索与筛选（全部 / 普通用户 / 系统账号 / 锁定）；只读，敏感字段脱敏（⚠️A8 / ⚠️A12）。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 系统用户/组只读适配（`/etc/passwd`、`/etc/group`、`/etc/shadow` 派生读取；复用 `internal/adapter/sysuser` 口径并扩展） | 用户、组、锁定/空口令状态与 shells 清单事实源 |
| sudoers.d 授权项管理（S-106-02） | sudo 授权来源只读摘要（面板管理文件与外部文件） |
| SSH 访问公钥管理（S-103-03） | 公钥数量与指纹摘要 |
| 登录会话/最后登录读取（`who` / `lastlog` 等，尽力而为，参数数组 R-08） | 附加信息（失败时为空不阻断） |
| 系统用户创建与删除（S-105-02）/ 用户锁定解锁与密码重置（S-105-03）/ SSH 访问公钥管理（S-103-03） | 可管理对象范围（root + 普通登录用户）与操作后刷新 |
| 安全基线巡检扫描（S-107-01） | 巡检 `empty_password` / `uid_zero_extra` 项复用本子模块的用户与空口令派生结论 |
| 审计记录（account-auth S-04） | 只读，不写审计 |

##### 2.2.3.2 系统用户创建与删除（S-105-02）

**功能说明**：创建普通登录用户：用户名白名单 `^[a-z_][a-z0-9_-]{0,31}$` 且不与现有用户/组冲突（冲突如实报错）；可设家目录（默认创建）、登录 shell（必须来自 `/etc/shells`，默认 `/bin/bash` 若可用）、主组（默认创建同名用户组，或选择已有非系统组）、附加组（可多选，限非系统组）；删除普通登录用户：仅允许 UID ≥ 1000 且 < 65534，默认保留家目录，显式勾选「同时删除家目录」须额外确认并警示，存在活动登录会话时提示风险；root 与系统账号受保护不可删除；全部命令参数数组（R-08）；写操作强确认并写审计（⚠️A8）。

**涉及用户类型**：- [✓] 管理员（admin） - [ ] 只读用户（readonly）（用户查看由 S-105-01 承载） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 系统用户列表与详情查看（S-105-01） | 对象范围校验（已存在/UID/普通用户标识）、shell 清单、主组/附加组候选 |
| 用户组查看与维护（S-106-01） | 已有非系统组候选与同名组冲突检查 |
| 用户管理命令适配（`useradd` / `userdel` 等，参数数组 R-08） | 创建与删除普通登录用户 |
| 审计记录（account-auth S-04） | 创建/删除成功写审计（R-03；用户名、UID、shell、组；不含任何凭据） |

##### 2.2.3.3 用户锁定解锁与密码重置（S-105-03）

**功能说明**：锁定/解锁普通登录用户（`usermod -L` / `usermod -U`；对象仅限 UID ≥ 1000 且 < 65534；状态与 S-105-01 的锁定布尔一致）；重置普通登录用户密码：两次输入确认一致、经标准输入传递（`chpasswd` 标准输入 `user:password`，不经 argv）、密码 8~128 字符且不含换行与 NUL、不回显、不落日志、不落审计明细、不落库、不落前端持久化存储；重置后不强制断开该用户已有登录会话（提示）；root 与系统账号不可锁定/解锁/重置密码；写操作强确认并写审计（⚠️A8 / ⚠️A12）。

**涉及用户类型**：- [✓] 管理员（admin） - [ ] 只读用户（readonly）（用户状态查看由 S-105-01 承载） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 系统用户列表与详情查看（S-105-01） | 对象校验（普通登录用户）与锁定状态核对 |
| 用户管理命令适配（`usermod -L/-U`、`chpasswd` 标准输入，参数数组 R-08；密码经 stdin 不进 argv） | 锁定/解锁与密码重置 |
| 审计记录（account-auth S-04） | 锁定/解锁/密码重置写审计（R-03；密码重置只记用户名与结果，绝不含密码） |

#### 2.2.4 用户组与 sudo 授权管理（S-106）

**功能说明**：Linux 用户组与 sudo 授权治理：用户组列表、创建/删除非系统组、成员增删；`/etc/sudoers.d` 授权项查看，以及面板管理文件的创建/编辑/删除，写入必经 `visudo -cf` 与 `visudo -c` 双重校验并在失败时自动回滚；外部维护的 sudoers 文件只读；不编辑 `/etc/sudoers` 主文件。⚠️A9。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看用户组与 sudo 授权摘要；无写入口） - [ ] 访客（未认证操作者）

##### 2.2.4.1 用户组查看与维护（S-106-01）

**功能说明**：查看全部用户组（组名、GID、成员列表、是否系统组〔GID < 1000〕）；创建非系统用户组（组名白名单，GID 由系统分配且 ≥ 1000）；删除非系统用户组（要求组内无成员且非任何用户的主组，否则拒绝并说明）；向非系统组添加/移除普通登录用户成员（`gpasswd -a` / `gpasswd -d`，参数数组 R-08）；系统组只读，不可增删改；写操作强确认并写审计（⚠️A9）。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看用户组列表与成员；无写入口） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 系统用户列表与详情查看（S-105-01） | 成员候选（普通登录用户）与主组归属校验 |
| 用户组命令适配（`groupadd` / `groupdel` / `gpasswd`，参数数组 R-08） | 用户组增删与成员增删 |
| sudoers.d 授权项管理（S-106-02） | 用户组授权主体存在性校验 |
| 审计记录（account-auth S-04） | 组增删与成员增删写审计（R-03） |

##### 2.2.4.2 sudoers.d 授权项管理（S-106-02）

**功能说明**：查看 `/etc/sudoers.d` 全部文件清单与授权摘要（文件名、属主/权限、首行标记判定是否面板管理、解析出的授权行摘要；外部维护文件只读）；对面板管理的授权项（首行 `# dougong: managed sudoers` 标记，命名 `dougong-user-<name>` / `dougong-group-<name>`，字符白名单，⚠️A9）执行创建、编辑、删除：授权项结构化为主体（用户或用户组，须已存在）+ 命令范围（ALL 或绝对路径命令列表，≤16 条，字符校验）+ 是否免密（NOPASSWD）；写回链：改前备份到 `security-backup/sudoers/<时间戳>/` → 写临时文件（0600）→ `visudo -cf <临时文件>` 单文件校验 → 原子替换 → `visudo -c` 全量校验 → 任一步失败自动恢复备份并报错；删除文件同样先备份并 `visudo -c` 校验（失败恢复）；不编辑 `/etc/sudoers` 主文件；写操作强确认并写审计（⚠️A9）。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看 sudoers.d 文件清单与授权摘要；无写入口） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| `visudo` 命令适配（`visudo -cf` / `visudo -c`，参数数组 R-08） | 单文件语法校验与全量校验（失败回滚） |
| 文件写回管线（白名单路径 + 备份 + 临时文件原子替换 + 失败回滚，⚠️A9 / ⚠️A16） | 写 `/etc/sudoers.d/dougong-{user,group}-<name>`；删除前备份 |
| 系统用户列表与详情查看（S-105-01）/ 用户组查看与维护（S-106-01） | 授权主体存在性校验与候选清单 |
| `visudo -c` 全量校验（只读） | 校验失败时恢复备份；读取既有 `sudoers.d` 文件摘要（只读） |
| 审计记录（account-auth S-04） | 授权项创建/更新/删除写审计（R-03；含主体、命令范围、NOPASSWD） |

#### 2.2.5 安全基线巡检（S-107）

**功能说明**：以实时只读扫描方式检查 12 项安全基线（⚠️A10，清单见附录D.5），逐项输出状态（pass / info / risk / unknown）、证据、建议与是否可一键修复并汇总统计；对 5 类可修复安全项（root SSH 登录、关闭 SSH 密码登录、关闭 SSH 空口令、已装 fail2ban 的 sshd jail 启用、authorized_keys 权限）勾选后强确认复用对应写回管线修复并自动复扫；不可自动修复项只提示与指引；实时只读、不落库、不缓存、不定时、无历史。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看巡检结果；无一键修复入口） - [ ] 访客（未认证操作者）

##### 2.2.5.1 安全基线巡检扫描（S-107-01）

**功能说明**：实时只读扫描 12 个基线项（⚠️A10）：`empty_password`、`uid_zero_extra`、`root_ssh_login`、`password_auth_enabled`、`permit_empty_passwords`、`max_auth_tries`、`ssh_port`、`open_ports_firewall`、`security_updates`、`selinux_apparmor`、`fail2ban_status`、`authorized_keys_permission`；逐项输出状态（pass / info / risk / unknown）、证据（如实系统事实）、建议与是否可一键修复（及修复动作标识），并汇总风险/提示/通过/无法判定数量；扫描只读、不修改系统、不落库、不缓存、不自动/不定时；平台不支持或依赖缺失时如实给 `unknown` 或 `info`（⚠️A18）；可重复执行（重新扫描，幂等）。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| SSH 环境识别与生效配置查看（S-103-01） | SSH 生效值证据（root 登录、密码登录、空口令、最大尝试次数、端口） |
| SSH 访问公钥管理（S-103-03） | `authorized_keys_permission` 项的证据与可修复性 |
| 运行状态与日志查看（S-104-04） | `fail2ban_status` 项（安装态、运行态、sshd jail 启用状态） |
| 系统用户列表与详情查看（S-105-01） | `empty_password`、`uid_zero_extra` 项的用户与空口令派生结论 |
| 安全更新检查与列表（S-108-01） | `security_updates` 项的安全更新数量 |
| firewall 端口放行查询 OHS（只读，B.3 已同步） | `open_ports_firewall` 项：监听端口与防火墙放行对照 |
| 系统安全模块检测（SELinux getenforce / AppArmor 状态，尽力而为，参数数组 R-08） | `selinux_apparmor` 项 |
| 审计记录（account-auth S-04） | 只读扫描，不写审计 |

##### 2.2.5.2 巡检项一键修复（S-107-02）

**功能说明**：对可一键修复项执行修复：`root_ssh_login`（写 `PermitRootLogin prohibit-password`）、`password_auth_enabled`（写 `PasswordAuthentication no`）、`permit_empty_passwords`（写 `PermitEmptyPasswords no`）、`fail2ban_status`（已安装且 sshd jail 未启用 → 启用 sshd jail 并按需启动 fail2ban 服务；未安装则不可修复仅指引）、`authorized_keys_permission`（修正 `.ssh` 700 / `authorized_keys` 600 / 属主；符号链接仅提示不自动修）；提交前列出将修复项、预期变更与影响并强确认；修复复用 S-103-02 / S-103-03 / S-104-02 写回管线（含备份、校验、失败回滚、reload）；修复完成后自动重新扫描并如实呈现结果；不可自动修复项仅展示建议与对应入口；写审计（⚠️A10）。

**涉及用户类型**：- [✓] 管理员（admin） - [ ] 只读用户（readonly）（巡检结果查看由 S-107-01 承载） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 安全基线巡检扫描（S-107-01） | 修复项来源（状态为 risk / info 且 fixable=true）与修复后复扫 |
| SSH 安全项结构化编辑（S-103-02） | 复用写回管线修复 SSH 可修复项 |
| SSH 访问公钥管理（S-103-03） | 复用权限修正通道修复 `authorized_keys_permission` |
| sshd jail 参数配置（S-104-02）/ fail2ban 安装与启停（S-104-01） | 启用 sshd jail；按需启动 fail2ban 服务 |
| 审计记录（account-auth S-04） | 一键修复写审计（R-03；逐项结果与回滚结论） |

#### 2.2.6 系统安全更新（S-108）

**功能说明**：面向系统补丁维度的安全更新管理：识别系统包管理器（apt / dnf），按安全更新口径列出待更新安全包（另提示其他可升级更新数量），支持管理员显式刷新软件源索引；选择安全更新经强确认后创建安全变更任务（`security_update_install`）经环境管理的系统包通道异步安装；不自动重启系统或服务，检测到需要重启时如实提示；系统包更新不可自动回滚并在确认时明确风险提示。⚠️A11。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly）（查看安全更新列表；无安装与刷新索引入口） - [ ] 访客（未认证操作者）

##### 2.2.6.1 安全更新检查与列表（S-108-01）

**功能说明**：识别系统包管理器（apt / dnf；yum 回退按 env-mgmt 系统包通道探测结果，⚠️A18）；按安全更新口径（⚠️A11，见附录D.6）列出待更新的安全包（包名、当前版本、候选版本、来源仓库/套件），并给出其他可升级更新数量；默认只读本机软件源索引、不联网；管理员可显式执行「刷新软件源索引」（经 env-mgmt 系统包通道，用户主动联网属 R-09 例外语义；不自动、不定时）；通道不可用或平台不支持时如实提示；只读不安装。

**涉及用户类型**：- [✓] 管理员（admin） - [✓] 只读用户（readonly） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 系统包通道 OHS（env-mgmt，B.5 已同步） | 通道识别、可升级包清单（含候选版本与来源）、显式刷新软件源索引 |
| 安全基线巡检扫描（S-107-01） | 巡检 `security_updates` 项复用本子模块的安全更新数量 |
| 安全更新安装（S-108-02） | 作为安装包清单与校验依据（仅允许安装列表内安全更新） |
| 审计记录（account-auth S-04） | 列表只读不写审计；刷新索引必写审计 `security_update_index_refreshed`（api §4.6.2，定稿） |

##### 2.2.6.2 安全更新安装（S-108-02）

**功能说明**：选择安全更新（勾选或全部）后强确认：列出将安装的包与版本，明确风险提示（系统包更新不可自动回滚、可能影响运行中的服务、不自动重启系统/服务）；确认后提交 `security_update_install` 安全变更任务（全机单在途互斥），由 C-18-01 后台经 env-mgmt 系统包通道安装；完成后如实展示结果（成功/失败、已安装包、输出尾部摘要、需要重启的系统或服务提示）并重新列出剩余安全更新；不自动重启系统或服务；写审计（⚠️A11）。

**涉及用户类型**：- [✓] 管理员（admin） - [ ] 只读用户（readonly）（安全更新列表查看由 S-108-01 承载） - [ ] 访客（未认证操作者）

**调用关系**：

| 调用模块/子模块 | 调用说明 |
|---------------|---------|
| 安全更新检查与列表（S-108-01） | 安装包清单来源与包名白名单校验；安装后剩余列表刷新 |
| 安全变更任务受理与执行（C-18-01） | 提交 `security_update_install` 任务并读取结果（重启需求提示等） |
| 安全变更任务跟踪（C-18-02） | 任务进度与详情呈现 |
| 系统包通道 OHS（env-mgmt，B.5 已同步） | 由 C-18-01 后台调用执行系统包安装/升级（参数数组 R-08） |
| 审计记录（account-auth S-04） | 任务受理与终态由 C-18-01 留痕；提交动作写审计（R-03） |

## 第三部分：应用架构树

> **由第二部分内容对应生成，第二部分任何变更必须同步更新本视图。** 结构：应用域 > 功能模块 > 功能子模块（含功能说明）。

```
斗拱面板 服务器安全（server-security）
├── 核心业务域
│   └── 安全变更任务执行（C-18）
│       ├── 安全变更任务受理与执行（C-18-01） — 受理 fail2ban 安装与安全更新安装任务：校验互斥→落库 pending→后台执行 running→终态并审计，重启在途置 failed，机制型
│       └── 安全变更任务跟踪（C-18-02） — 任务列表与详情（动作/状态/输出尾部/失败原因/结果摘要/重启提示），两角色只读可看
├── 支撑业务域
│   ├── SSH 安全防护（S-103）
│   │   ├── SSH 环境识别与生效配置查看（S-103-01） — sshd 安装/运行态、Include 与 drop-in 解析、sshd -T 生效值、主配置与 drop-in 只读原文
│   │   ├── SSH 安全项结构化编辑（S-103-02） — 12 受管安全项；drop-in 优先；备份→sshd -t→失败回滚→reload→sshd -T 复核；防锁死检查与强确认
│   │   └── SSH 访问公钥管理（S-103-03） — root 与普通用户 authorized_keys：类型/SHA256 指纹/注释查看、粘贴添加、按指纹删除、700/600 权限校验修正；不返回公钥原文与私钥
│   ├── fail2ban 登录防护（S-104）
│   │   ├── fail2ban 安装与启停（S-104-01） — 探测已装；经 env-mgmt 系统包通道安装（安全变更任务）；启停/重启/开机自启经 SysdGateway
│   │   ├── sshd jail 参数配置（S-104-02） — enabled / maxretry / findtime / bantime / ignoreip；写 jail.d/99-dougong-sshd.local；fail2ban-client -t 校验失败回滚；重启生效
│   │   ├── 封禁列表查看与解封（S-104-03） — sshd jail 封禁 IP 列表与其他 jail 只读概览；解封指定 IP；不手动加封
│   │   └── 运行状态与日志查看（S-104-04） — 安装/运行态、jail 列表与计数、日志尾部（fail2ban.log 白名单或 journal 回退）
│   ├── Linux 系统用户管理（S-105）
│   │   ├── 系统用户列表与详情查看（S-105-01） — UID/GID/家目录/shell/锁定与空口令派生/所属组/sudo 来源/SSH 指纹摘要/登录信息；不含口令哈希
│   │   ├── 系统用户创建与删除（S-105-02） — 普通用户创建（家目录/shell 来自 /etc/shells/主组与附加组）；删除默认保留家目录；root 与系统账号保护
│   │   └── 用户锁定解锁与密码重置（S-105-03） — usermod -L/-U；chpasswd 标准输入（不回显/不落日志/不落库）；不断开已有会话
│   ├── 用户组与 sudo 授权管理（S-106）
│   │   ├── 用户组查看与维护（S-106-01） — 用户组列表、创建/删除非系统组、成员增删（仅普通用户与非系统组）
│   │   └── sudoers.d 授权项管理（S-106-02） — 全量文件只读展示；面板管理文件（dougong-user/group-<name>）结构化授权；visudo -cf/-c 校验失败回滚；不改主 sudoers
│   ├── 安全基线巡检（S-107）
│   │   ├── 安全基线巡检扫描（S-107-01） — 12 项实时只读扫描：状态（pass/info/risk/unknown）+ 证据 + 建议 + 是否可修复 + 汇总；不落库不定时
│   │   └── 巡检项一键修复（S-107-02） — 5 类可修复项强确认后复用写回管线修复并自动复扫；其余只提示指引
│   └── 系统安全更新（S-108）
│       ├── 安全更新检查与列表（S-108-01） — apt/dnf 安全更新口径；包名/当前版/候选版/来源；显式刷新软件源索引；默认只读本机索引
│       └── 安全更新安装（S-108-02） — 选中或全部安装；强确认含风险提示；异步任务 security_update_install；不自动重启；重启需求提示
├── 基础数据域
│   └── —（无；SSH 受管键集与巡检项清单为编译期常量，系统实况均为运行时投影或系统文件事实源）
└── 平台支撑域
    └── —（无；命令执行与文件读写适配为后端实现细节，systemd / 包管理器 / 防火墙通道复用既有共享适配层与提供方 OHS）
```

## 附录

### 附录A：机制型子模块与功能清单覆盖映射

> 部分功能子模块为机制型（无独立菜单页面），其业务行为经宿主菜单、全局行为或数据呈现面在功能清单（function-list-server-security.md）中覆盖，映射如下：

| 机制型子模块 | 承载菜单/全局行为 | 功能清单覆盖位置 |
|-------------|------------------|----------------|
| 安全变更任务受理与执行（C-18-01） | 随「fail2ban 安装」与「安全更新安装」提交自动触发（无独立菜单入口）；结果经「安全任务记录」呈现 | 全局行为；「fail2ban 安装与启停」「安全更新安装」「安全任务列表 / 安全任务详情」功能点描述内体现（任务状态机、互斥、重启中断、输出尾部与审计） |

### 附录B：跨模块契约、模块边界与 D1 设计口径

**跨模块契约**：

| 契约 | 方向 | 内容 |
|------|------|------|
| 会话鉴权、权限键与只读边界（account-auth S-03 / S-03-04，既有 + B.1 已同步） | 本模块消费 | 全部面板接口位于登录会话之后；读接口 `security.view`、写接口 `security.manage` + CSRF；只读角色持 `security.view` 可查看，全部写被服务端拒绝（ADR-018）；访客不可；新增权限键 `security.view` / `security.manage`（分组「服务器安全」；非保留；`security.manage` 蕴含 `security.view`；权限目录 40→42 键：view 16→17、manage 15→16、sensitive 9 不变；内置只读查看键 16→17）；已同步登记 api-account-auth.md v2.14 增量 v2.14（B.1，2026-12-26）；代码阶段同步 `internal/service/auth/permissions.go` 与角色计数测试（42 键 / readonly 17 键） |
| 审计写入（account-auth S-04，既有 + B.1 已同步） | 本模块消费 | 全部变更类操作按 R-03 写审计（对象、动作、结果；detail 不含口令、密码、公钥原文、私钥等敏感值）；23 个审计动作码已入审计字典（api-account-auth.md v2.14 §3.4，259→282）；前端 `AUDIT_ACTION_TEXT` 同步归前端代码阶段 |
| 菜单与路由挂载（panel-core S-09 / S-10，既有 + B.2 已同步） | 本模块消费 | 新增侧边菜单「服务器安全」与路由 `/security`：菜单项 `{Key:'security', Permission:'security.view', Title:'服务器安全', Path:'/security', Icon:'shield', Order:710, Visibility:[admin, readonly]}`（Entry 权限键声明，旧 Visibility 保留兼容；图标 D4 定稿 `shield`）；前端路由 `/security` 位于 requiresAuth 布局下、`permission: 'security.view'`；面板监听端口经 `internal/config` 进程内只读直读（端口冲突校验）；B.2 已同步登记（api-panel-core.md v3.10 增量 v3.10，2026-12-26）；代码阶段：main.go ModuleMenuRegistry、前端路由与 `MENU_ICONS`（`shield` 已有映射） |
| 防火墙端口放行查询 OHS（firewall 提供，只读，B.3 已同步） | 本模块消费 | 只读进程内 OHS：`FirewallAllowanceGateway`——按端口/协议查询当前后端是否放行（返回后端类型与匹配规则摘要）；监听端口与防火墙放行对照清单（复用 firewall S-43-02 口径）；用于 S-103-02 改端口前防锁死检查与 S-107-01 `open_ports_firewall` 巡检项；**不新增/修改防火墙规则**，规则日常治理仍归 firewall；方法签名 `PortAllowStatus` / `ListenPortComparison` 见 api-firewall.md v1.4（B.3 已同步，2026-12-26） |
| systemd 通道复用与扩展（service-mgmt 共享适配层，既有 + B.4 已同步） | 本模块消费 | 复用 `SysdGateway`：`GetUnit`（`sshd.service` / `ssh.service` / `fail2ban.service` 状态与自启）、`StartUnit` / `StopUnit` / `RestartUnit` / `EnableUnit` / `DisableUnit`；**新增 `ReloadUnit(ctx, name) (JobResult, error)`**（共享适配层扩展，供 sshd reload 优先、reload 失败回退 `RestartUnit`，其他模块 graceful reload 可复用；签名与语义见 api-service-mgmt.md v1.3）；复用 `JournalGateway.Read` 作为 fail2ban 日志回退（unit=`fail2ban.service`）；系统服务清单治理仍归 service-mgmt；B.4 已同步登记（api-service-mgmt.md v1.3 增量 v1.3，2026-12-26）；代码阶段：`internal/adapter/sysd` 实现 `ReloadUnit` |
| 系统包通道 OHS（env-mgmt 提供，B.5 已同步） | 本模块消费 | 进程内 OHS：`SystemPackageGateway`——`DetectSystemChannel`（apt/dnf 可用性）、`RefreshIndex`（apt-get update / dnf makecache）、`ListUpgradable`（可升级包清单：name / currentVersion / candidateVersion / source / origin）、`InstallSystemPackages`（按包名列表安装/升级；apt 非交互 + `--force-confdef --force-confold`、dnf `-y`；参数数组 R-08；执行并回传输出尾部；超时 600s〔D-05〕）、`QueryInstalled`（已装包与版本查询）；用于 S-104-01 fail2ban 安装、S-108-01 检查与刷新索引、S-108-02 安全更新安装（经 C-18-01 后台执行）；不做环境台账变更、不新增 env_type；安全更新口径判定、强确认与任务台账归 server-security；B.5 已同步登记（api-env-mgmt.md v1.15 增量 v1.15，2026-12-26）；代码阶段：`internal/service/envmgmt` 导出与 `internal/adapter/envpack` 扩展 |
| 系统用户实况只读适配（terminal 模块 `internal/adapter/sysuser` 口径，既有共享资产） | 本模块复用口径（非模块调用） | 系统用户实况按 `/etc/passwd` 等系统文件直读（与 terminal 只读用户清单同口径），扩展 `/etc/group`、`/etc/shadow` 派生布尔与 `/etc/shells`；不通过 HTTP 跨模块自调用，不改 terminal 行为 |
| 帮助文档（help，规划中后续） | 后续待同步（备注，不阻塞） | 后续帮助文档可增补「服务器安全」模块功能手册、`SEC_` 错误码释义与安全基线说明；本轮不修改 help 产物 |

**附录B.2 跨模块契约同步登记（B.1~B.5 已于 2026-12-26 在提供方 API 文档同步登记；server-security 侧消费方登记如下）**：

| 编号 | 提供方模块 | 约定契约 | 消费场景 | 同步状态 / 登记落点 |
|------|-----------|----------|----------|------------------|
| B.1 | account-auth | 权限键 `security.view` / `security.manage` 入权限目录（40→42；readonly 16→17）；审计动作码 23 码入审计字典 | 全部读写接口守卫、菜单权限过滤、审计留痕 | **已同步**（2026-12-26）：api-account-auth.md v2.14 增量 v2.14（权限目录 40→42、审计字典 259→282）；代码阶段：`internal/service/auth/permissions.go` 与角色计数测试（42 键 / readonly 17 键）、前端 `AUDIT_ACTION_TEXT` |
| B.2 | panel-core | 菜单项 `security`（Permission `security.view` / Title 服务器安全 / Path `/security` / Icon `shield` / Order 710 / Visibility [admin, readonly]）、前端路由 `/security`、面板监听端口只读 | 菜单与路由挂载；端口冲突校验 | **已同步**（2026-12-26）：api-panel-core.md v3.10 增量 v3.10（菜单登记）；代码阶段：`cmd/dougong/main.go` 菜单装配、前端路由与 `MENU_ICONS` |
| B.3 | firewall | 只读 OHS `FirewallAllowanceGateway`：端口放行状态查询（`PortAllowStatus`）+ 监听端口与放行对照（`ListenPortComparison`，复用 S-43-02 口径） | S-103-02 改端口前检查；S-107-01 `open_ports_firewall` 巡检项 | **已同步**（2026-12-26）：api-firewall.md v1.4 增量 v1.4（只读 OHS 提供方登记）；firewall Service 导出读契约（不新增/修改规则写入方法） |
| B.4 | service-mgmt | `SysdGateway` 复用（GetUnit / Start / Stop / Restart / Enable / Disable）+ **新增 `ReloadUnit(ctx, name)`**；`JournalGateway` 复用 | sshd reload 优先与状态、fail2ban 服务启停与状态、fail2ban 日志回退 | **已同步**（2026-12-26）：api-service-mgmt.md v1.3 增量 v1.3（SysdGateway 扩展 `ReloadUnit` + JournalGateway 复用）；代码阶段：`internal/adapter/sysd` 实现 `ReloadUnit`（dbus Manager.ReloadUnit / TryRestartUnit 语义） |
| B.5 | env-mgmt | 进程内 OHS `SystemPackageGateway`（`DetectSystemChannel` / `RefreshIndex` / `ListUpgradable` / `InstallSystemPackages` / `QueryInstalled`） | fail2ban 安装；安全更新检查与刷新索引；安全更新安装（经 C-18-01） | **已同步**（2026-12-26）：api-env-mgmt.md v1.15 增量 v1.15（系统包通道 OHS 提供方登记）；代码阶段：`internal/service/envmgmt` 导出、`internal/adapter/envpack` 扩展 |

**模块边界（与既有模块分界，沿 D0 澄清与 BA 1.4）**：

| 事项 | 归属 |
|------|------|
| SSH 安全项结构化编辑、写回管线、防锁死检查、公钥管理 | server-security（S-103）；防火墙规则增删归 firewall（本模块只读查询放行状态）；sshd 服务启停治理归 service-mgmt（本模块经共享 SysdGateway 触发重载/重启） |
| fail2ban sshd jail 参数、封禁列表与解封、状态与日志、安装与启停 | server-security（S-104）；包安装执行经 env-mgmt 系统包通道；服务启停经 SysdGateway |
| Linux 系统用户/用户组/sudoers.d/密码重置 | server-security（S-105 / S-106）；系统用户只读实况口径复用 `adapter/sysuser` 资产 |
| 安全基线巡检与一键修复 | server-security（S-107）；巡检只读读取 firewall / env-mgmt / SysdGateway 提供的实况或 OHS |
| 系统安全更新检查与安装 | server-security（S-108）；实际包安装经 env-mgmt 系统包通道；任务台账归 C-18 |
| 安全变更任务台账与后台执行（`security_task`，迁移 050） | server-security（C-18） |
| 防火墙规则增删改与面板端口保护 | firewall（本模块不写规则，仅只读检查与提示） |
| systemd 单元启停/自启/日志治理（含 `ReloadUnit` 共享实现） | service-mgmt（共享适配层扩展；系统服务清单治理不变） |
| 系统包索引刷新、包安装执行通道与包管理纪律 | env-mgmt（本模块只提交系统包操作请求，不直接调用 apt/dnf） |
| 面板账号、会话、角色权限、审计、安全入口、HTTPS 证书 | account-auth / panel-core（本模块不修改面板自身安全） |
| SSH 客户端/远程连接/堡垒机、跨机批量、私钥托管/生成/导出、fail2ban 自定义 filter/jail、PAM/LDAP/AD/SSSD、sysctl 调优、文件完整性/IDS、漏洞扫描、定时巡检/历史、系统更新自动回滚、sudoers 主文件编辑 | 不做（OUT，BA 1.4 / ⚠️A17） |

**D1 设计口径落定（承接 BA ⚠️A1~A18，细则见附录D）**：

| 编号 | 口径 | 落点 |
|------|------|------|
| ⚠️A1 | 模块名 `server-security`；四类范围全选；同机 Linux + systemd（Debian 11+ / Ubuntu 20.04+ / RHEL 9 系）；非 Linux/无 systemd 不支持 | 全模块；S-103-01 / S-107-01 / S-108-01 能力位 |
| ⚠️A2 | SSH 受管安全项 12 项；其余仅只读 | S-103-02；附录D.1 |
| ⚠️A3 | drop-in 优先 `/etc/ssh/sshd_config.d/00-dougong.conf`，无 Include 回退主配置受控块；备份保留 20 份；备份→原子写→`sshd -t`→失败回滚→reload→`sshd -T` 复核 | S-103-02；附录D.1 |
| ⚠️A4 | 防锁死检查（端口占用/面板端口/防火墙放行/SELinux 标签/当前会话）；高风险强确认；硬拒绝密码与公钥同时关闭；无公钥关闭密码登录强警示；不自动断开会话；不自动改防火墙/SELinux | S-103-02；附录D.1 |
| ⚠️A5 | authorized_keys 范围 root + UID 1000~65533；仅类型/SHA256 指纹/注释；粘贴添加（白名单/拒绝 options 与证书/查重）；按指纹删除；700/600/属主校验修正；拒绝符号链接；不返回公钥原文与私钥；不做生成/导出/导入 | S-103-03；附录D.2 |
| ⚠️A6 | fail2ban 仅 sshd jail 5 参数；落点 `jail.d/99-dougong-sshd.local`；`fail2ban-client -t` 校验失败回滚；其他 jail 只读；解封仅 sshd jail；不手动加封 | S-104-02 / S-104-03；附录D.3 |
| ⚠️A7 | fail2ban 安装经 env-mgmt 系统包通道（任务 `fail2ban_install`），不代配第三方源；启停经 SysdGateway；日志优先 `fail2ban.log` 回退 journal | S-104-01 / S-104-04；附录D.3 |
| ⚠️A8 | 系统用户写范围 UID 1000~65533；root/系统账号保护；创建/删除/锁定解锁/密码规则与 stdin 传递；不断开已有会话 | S-105；附录D.4 |
| ⚠️A9 | 用户组只写非系统组；sudoers.d 仅面板管理文件可写（标记与命名）、结构化授权、`visudo -cf` + `visudo -c` 校验失败回滚；不改主 sudoers | S-106；附录D.4 |
| ⚠️A10 | 巡检 12 项清单与判定；状态 pass/info/risk/unknown；只读不落库不定时；5 类可修复项与复扫 | S-107；附录D.5 |
| ⚠️A11 | 安全更新口径 apt `-security` 来源 / dnf `--security`；仅列安全更新；默认只读本机索引、显式刷新索引；异步任务 `security_update_install`；不自动重启；重启需求提示 | S-108；附录D.6 |
| ⚠️A12 | 权限键 `security.view` / `security.manage`（40→42；readonly 16→17）；只读脱敏；永不返回口令哈希/私钥/公钥原文；密码不落日志/审计/库 | 全模块；附录D.7 |
| ⚠️A13 | `security_task` 表迁移 050（纯建表）；动作 `fail2ban_install` / `security_update_install`；状态机 pending→running→succeeded/failed；全机互斥；重启在途置 failed；其余零持久化；`SEC_` 错误码族预留 | C-18；附录D.7 |
| ⚠️A14 | 跨模块契约 B.1~B.5 已于 2026-12-26 在提供方 API 文档同步登记（已同步；firewall / service-mgmt / env-mgmt / account-auth / panel-core） | 附录B / B.2 |
| ⚠️A15 | 菜单「服务器安全」`/security`（Permission `security.view`、Visibility [admin, readonly]、Order 710、图标 `shield`）；单页 7 页签（SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录，定稿） | 附录B B.2；FL |
| ⚠️A16 | R-08 参数数组；白名单路径防穿越/符号链接；统一写回管线；写操作互斥幂等；示例仅 `example.com` / `203.0.113.10`；零遥测（除用户主动刷新索引） | 全模块；附录D.7 |
| ⚠️A17 | 不做边界（BA 1.4 OUT）；不提供 CLI 子命令 | 全模块 |
| ⚠️A18 | sshd 单元自动解析 `sshd.service` / `ssh.service`；fail2ban 单元 `fail2ban.service`；包管理器按通道探测；SELinux/AppArmor 检测尽力而为 | S-103-01 / S-104-04 / S-107-01 |

**D0 §6 留待设计阶段事项落定对照**：

| D0 §6 事项 | D1 落定 | 落点 |
|-----------|---------|------|
| 模块名 `server-security` 确认；子模块编码 S-103 起划分；权限键命名/类别/分组与权限目录计数（40→42）与角色测试同步；菜单名称/图标/Order | 模块名 `server-security`；核心业务域 C-18（安全变更任务执行）+ 支撑业务域 S-103~S-108；权限键 `security.view` / `security.manage`（分组「服务器安全」，非保留，manage 蕴含 view；权限目录 40→42：view 16→17 / manage 15→16 / sensitive 9 不变；readonly 16→17）；菜单「服务器安全」`/security`、Permission `security.view`、Order 710、图标 `shield` | 1.1 / 附录B B.1~B.2 |
| sshd 配置写入策略：drop-in 路径、主配置结构化编辑边界、Include 检测、`sshd -T` 解析、reload vs restart、SELinux 端口标签、备份保留与回滚粒度 | drop-in `/etc/ssh/sshd_config.d/00-dougong.conf` 优先、无 Include 回退主配置受控块；`sshd -T` 生效值复核；reload 优先（新增 `ReloadUnit`）、不支持/失败回退 restart；SELinux 只读检测并提示命令；备份 `security-backup/sshd/<时间戳>/` 每文件保留 20 份；失败自动回滚原文件并重载 | ⚠️A2~A4；附录D.1 |
| authorized_keys 管理范围、公钥格式校验与注释、重复键判定、权限修复策略、是否支持导入文件 | root + UID 1000~65533；单行纯公钥类型白名单、拒绝 options/证书；同 SHA256 指纹判重；`.ssh` 700 / `authorized_keys` 600 / 属主校验与修正；不支持导入文件与密钥生成 | ⚠️A5；附录D.2 |
| fail2ban 安装/启用经 env-mgmt 包管理器通道的跨模块契约、已装未装判定、jail 配置落点、参数校验、`fail2ban-client` 封装与封禁列表解析、解封语义 | 系统包通道 OHS（B.5）；已装判定=可执行+服务单元；落点 `jail.d/99-dougong-sshd.local`；5 参数范围与 IP/CIDR 校验；`fail2ban-client status sshd` 解析、`set sshd unbanip` 解封；仅 sshd jail 解封 | ⚠️A6 / ⚠️A7；附录B B.5；附录D.3 |
| Linux 用户操作细节：UID 范围与 root/系统账号保护、新建用户默认组与 shell 白名单、删除家目录保留策略、sudoers.d 命名/模板/`visudo -c` 校验与回滚、密码策略与 stdin 传递、用户组管理、用户列表附加信息（登录会话/最后登录） | 写操作 UID 1000~65533；root/系统账号保护；shell 来自 `/etc/shells`、主组默认同名组或已有非系统组；删除默认保留家目录；sudoers 仅面板管理文件 `dougong-{user,group}-<name>`，授权项结构化，`visudo -cf` + `visudo -c` 失败回滚；密码 8~128 字符 `chpasswd` stdin 不落日志/回显/库；组只写非系统组；登录会话/最后登录尽力而为 | ⚠️A8 / ⚠️A9；附录D.4 |
| 巡检项清单与判定阈值、一键修复覆盖范围、系统更新口径、巡检是否定时/落库/历史 | 12 项巡检清单与阈值（附录D.5）；状态 pass/info/risk/unknown；可一键修复 5 项；安全更新口径（附录D.6）；巡检实时只读、不落库、不定时、无历史；任务表迁移 050 仅用于 `security_task` | ⚠️A10 / ⚠️A11 / ⚠️A13；附录D.5 / D.6 |
| 跨模块 OHS 契约（firewall / service-mgmt / env-mgmt / account-auth / panel-core）与提供方文档同步轮安排 | B.1~B.5 五项契约已于 2026-12-26 在提供方 API 文档同步登记（已同步，附录B.2） | 附录B / B.2 |
| 页面结构（`/security` 单页多页签 vs 多路由）、读写分离/只读视角、强确认交互、危险等级标注 | 单页 7 页签（SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录，定稿）；只读同页隐藏写入口；两步强确认（首次不带 confirmDanger → SEC_004 → 确认弹层展示 risks → 带 confirmDanger:true 重试）与危险标记见 D4 PageSpec（定稿） | ⚠️A15；FL |
| 错误码 `SEC_` 族编号与文案；审计动作码清单；新增枚举登记 | `SEC_001~044` 已定稿（server-security-api.md §3.4）；23 个审计动作码已定稿（附录D.7；已入 api-account-auth.md v2.14 §3.4）；枚举池定稿 7 项（`ssh_permit_root_login` / `ssh_key_type` / `security_check_status` / `security_task_action` / `security_task_status` 5 项 D2 定稿 + `security_check_fix_result` / `security_task_package_result` 2 项 D3 新增定稿） | ⚠️A13；附录D.7；`04-business-enum.md` |
| 是否需要 CLI 命令（如 `dougong security ...`） | 不做（D0 默认；D1 评估无明确必要，全部功能经面板会话与权限守卫） | ⚠️A17 |

### 附录C：待复核清单（D1 设计默认）

> 与 BA 附录C 对应：本模块全部口径为 D1 设计默认——**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留）**；其中影响后续 D2/D3/D4 拆分的关键默认如下。

| 编号 | 默认项 | 若需调整的影响面 |
|------|--------|-----------------|
| ⚠️A1 / ⚠️A2 | 模块名 `server-security`、四类范围全选、仅同机 Linux+systemd；SSH 12 受管安全项清单 | D2 FR 范围、D3 接口字段、D4 表单字段；S-103 全部子模块 |
| ⚠️A3 / ⚠️A4 | SSH 写入策略（drop-in 优先 + 主配置回退 + 备份保留 20 份 + `sshd -t` 校验回滚 + reload/复核）；防锁死检查与强确认/硬拒绝口径 | S-103-02 的 D2 规则、D3 写回契约与错误码、D4 确认交互 |
| ⚠️A5 | authorized_keys 范围 root + UID 1000~65533、仅类型/指纹/注释、粘贴添加/按指纹删除/权限修正、不支持导入与密钥生成 | S-103-03 的 D2/D3/D4 设计与巡检 `authorized_keys_permission` |
| ⚠️A6 / ⚠️A7 | fail2ban 仅 sshd jail 5 参数与落点、校验回滚；安装经 env-mgmt 系统包通道（任务 `fail2ban_install`）、不代配第三方源、日志来源 | S-104 全部子模块；B.5 契约；D3 任务动作与错误码 |
| ⚠️A8 / ⚠️A9 | 系统用户写范围 UID 1000~65533 与 root/系统账号保护；用户组非系统组边界；sudoers.d 仅面板管理文件可写与 `visudo` 校验回滚 | S-105 / S-106 的 D2 FR、D3 接口与 D4 表单/强确认 |
| ⚠️A10 | 12 项巡检清单与判定阈值、状态取值、5 类可修复项与复扫；不落库不定时无历史 | S-107 的 D2 FR、D3 响应结构与 D4 页面；枚举 `security_check_status` |
| ⚠️A11 | 安全更新口径（apt `-security` / dnf `--security`）、显式刷新索引、异步任务 `security_update_install`、不自动重启 | S-108 的 D2 FR、D3 接口与任务动作、D4 确认交互 |
| ⚠️A12 | 权限键 `security.view` / `security.manage`、权限目录 40→42、readonly 16→17；只读脱敏与敏感数据底线 | account-auth 权限目录与角色测试、全部接口守卫、D4 只读负空间 |
| ⚠️A13 | `security_task`（迁移 050）与状态机/互斥/重启恢复；其余零持久化；`SEC_` 错误码族预留 | D2 领域模型与聚合根、D3 表结构与错误码/审计码 |
| ⚠️A14 | 跨模块契约 B.1~B.5 已于 2026-12-26 在提供方 API 文档同步登记（已同步；firewall / service-mgmt / env-mgmt / account-auth / panel-core） | 提供方同步轮；涉及 D3 契约签名与接口字段 |
| ⚠️A15 | 菜单 `/security`（Order 710、Permission `security.view`、图标 `shield`）、单页 7 页签结构（SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录） | panel-core 菜单登记（B.2 已同步 api-panel-core.md v3.10）、D4 路由与 PageSpec（已定稿） |
| ⚠️A16~⚠️A18 | 安全与工程底线；不做边界与不提供 CLI；sshd 单元解析、包通道探测、SELinux/AppArmor 尽力而为 | 全模块 D2/D3/D4 约束与平台适配 |

### 附录D：关键设计口径（D1 设计默认）

> 本节为 server-security 的架构级口径约定（D2 PRD、D3 API/契约与 D4 PageSpec 细化字段、错误码、表结构与交互时不得改变以下原则：只读不落库的巡检与实况、写入必先备份并校验失败回滚、敏感数据永不外泄、危险动作强确认、全部变更审计、参数数组 R-08、白名单路径）。

**D.1 SSH 受管安全项清单与校验/防锁死口径**

| 键 | sshd 指令 | 类型 / 取值 | 校验与默认 | 危险标记 |
|----|-----------|-------------|-----------|---------|
| `port` | `Port` | 整数 1~65535（单端口） | 不得被占用、不得等于面板监听端口；改端口需强确认 + 当前 SSH 活跃会话提示 + 只读检查防火墙放行与 SELinux 端口标签（提示命令，不自动修改） | 高风险 |
| `permitRootLogin` | `PermitRootLogin` | `yes` / `no` / `prohibit-password` / `forced-commands-only` | 枚举（枚举池 `ssh_permit_root_login` 定稿）；设为 `yes` 提示风险；设为 `no` / `prohibit-password` 需强确认 | 高风险 |
| `passwordAuthentication` | `PasswordAuthentication` | `yes` / `no` | 设为 `no` 需强确认；未检测到任何可用公钥时强警示并要求显式确认；与 `pubkeyAuthentication=no` 同时出现时硬拒绝 | 高风险 |
| `pubkeyAuthentication` | `PubkeyAuthentication` | `yes` / `no` | 设为 `no` 需强确认；与 `passwordAuthentication=no` 同时出现时硬拒绝 | 高风险 |
| `permitEmptyPasswords` | `PermitEmptyPasswords` | `yes` / `no` | 设为 `yes` 提示高风险（强烈建议 `no`）并需强确认；设为 `no` 常规 | 高风险（设为 yes 时） |
| `maxAuthTries` | `MaxAuthTries` | 整数 1~10 | 范围校验 | 常规 |
| `maxSessions` | `MaxSessions` | 整数 1~100 | 范围校验 | 常规 |
| `loginGraceTime` | `LoginGraceTime` | 整数 0~600（秒） | 范围校验 | 常规 |
| `clientAliveInterval` | `ClientAliveInterval` | 整数 0~3600（秒） | 范围校验 | 常规 |
| `clientAliveCountMax` | `ClientAliveCountMax` | 整数 0~100 | 范围校验 | 常规 |
| `allowUsers` | `AllowUsers` | 字符串数组（空白分隔，≤64 项，每项 ≤128 字符，`^[A-Za-z0-9_.@*?-]+$`） | 逐项校验；与 `denyUsers` 同项冲突时提示；空数组=不写该指令（清除受管值） | 常规 |
| `denyUsers` | `DenyUsers` | 字符串数组（同 `allowUsers`） | 同上 | 常规 |

- **写入落点**：优先 `/etc/ssh/sshd_config.d/00-dougong.conf`（仅当主配置 `Include` 覆盖 `/etc/ssh/sshd_config.d/*.conf`，且该文件名排序最前以确保 first-match-wins 生效；写入后以 `sshd -T` 复核受管键生效值等于期望值，不一致则恢复备份并报错）；无 `Include` 或该目录未被加载时，写主配置 `/etc/ssh/sshd_config` 的 `# BEGIN dougong managed` / `# END dougong managed` 受控块（保留其余行与注释原样）；主配置被手工改动导致受控块重复/损坏时如实报错不强行覆盖。
- **写回管线**：改前备份 →（临时文件）原子写 → `sshd -t` 校验 → 失败恢复备份并报错（含 stderr 摘要）→ reload（`SysdGateway.ReloadUnit` 优先；不支持/失败回退 `RestartUnit`）→ `sshd -T` 生效值复核 → 服务状态确认；reload/重启失败恢复备份并重新加载原配置后报错；写操作互斥、幂等（目标值已生效则不改写不重载）。
- **生效值读取**：`sshd -T` 输出键名大小写不敏感解析；受管键未出现时按 sshd 默认语义呈现（如 `PermitRootLogin` 默认 `prohibit-password`、`PasswordAuthentication` 默认 `yes`、`MaxAuthTries` 默认 6 等，D2/D3 固化默认值表）；无权限/sshd 未安装时如实错误。
- **防锁死**：防火墙检查（firewall OHS）与新端口 SELinux 标签检查（`getenforce` + `semanage port -l`，尽力而为）只作风险提示与强确认依据，不自动修改防火墙规则或 SELinux 标签；当前 SSH 活跃会话（`who` / `ss` 读取）只作风险提示，不自动断开；只读/无法读取依赖时按「未知」提示并要求确认，不阻断除硬拒绝外的正常保存。

**D.2 SSH 访问公钥管理口径**

- **可管理对象**：root（UID 0）+ 普通登录用户（UID ≥ 1000 且 < 65534）；系统账号（UID 1~999、65534）不展示/不管理公钥。
- **路径**：`<home>/.ssh/authorized_keys`；home 取自 `/etc/passwd` 对应字段，须为绝对路径、位于白名单根（`/root` 与常规用户家目录）且 EvalSymlinks 后仍在白名单内；`.ssh` 或 `authorized_keys` 为符号链接时拒绝读写并报错（巡检中如实提示需人工）。
- **列表字段**：用户、密钥类型（枚举池 `ssh_key_type` 定稿）、SHA256 指纹、注释、行号、所在文件权限状态；**不返回公钥原文、永不接触私钥**。
- **添加**：粘贴单行纯公钥（`类型 base64 [注释]`），长度上限 4 KiB；类型白名单 `ssh-ed25519` / `ssh-rsa` / `ecdsa-sha2-nistp256` / `ecdsa-sha2-nistp384` / `ecdsa-sha2-nistp521` / `sk-ssh-ed25519@openssh.com` / `sk-ecdsa-sha2-nistp256@openssh.com`；拒绝 `ssh-dss`、证书（`ssh-*-cert-v01@openssh.com`）与任何 options（`command=`、`from=` 等）；以 SHA256 指纹判重（同用户已有同指纹拒绝）；保留原文件内容与行序、确保以换行结尾；文件不存在时新建（`.ssh` 700、文件 600、属主为对应用户）。
- **删除**：按 SHA256 指纹定位并删除对应行；不存在时如实报错；同指纹多行时删除匹配行并说明。
- **权限校验与修正**：`.ssh` 目录 700、`authorized_keys` 600、属主为对应用户（属组为对应主组）；修正仅对存在且非符号链接的路径执行；写前备份到 `{面板数据目录}/security-backup/ssh/<时间戳>/`。
- **不做**：密钥对生成、私钥托管/导出、文件导入、批量导入、未授权选项/证书模式。

**D.3 fail2ban sshd jail 参数与配置落点**

| 参数 | 键 | 类型 / 取值 | 校验 |
|------|----|-------------|------|
| 启用开关 | `enabled` | 布尔 true / false | 写 `enabled = true\|false` |
| 最大失败次数 | `maxretry` | 整数 1~20 | 范围校验 |
| 统计时间窗 | `findtime` | 整数 60~31536000（秒） | 范围校验 |
| 封禁时长 | `bantime` | 整数 60~31536000（秒） | 范围校验（不提供 `-1` 永久封禁） |
| 忽略地址 | `ignoreip` | 字符串数组（空白分隔 IP/CIDR，≤64 项，每项合法 IPv4/IPv6 或 CIDR） | 逐项校验 |

- **落点**：`/etc/fail2ban/jail.d/99-dougong-sshd.local`（`[sshd]` 段仅写受管键，其余内容不生成）；不改 `/etc/fail2ban/jail.conf`、`jail.local` 与其他 jail.d 文件；读取当前参数时按 fail2ban 配置读取顺序（`jail.conf` → `jail.d/*.conf` → `jail.local` → `jail.d/*.local`）解析受管键生效值（解析口径与默认值回显见 server-security-api.md §4.3.1）。
- **写回管线**：备份 `{面板数据目录}/security-backup/fail2ban/<时间戳>/` → 临时文件原子写 → `fail2ban-client -t` 校验 → 失败恢复备份并报错 → 重启 `fail2ban.service`（`SysdGateway.RestartUnit`）→ 状态确认（`fail2ban-client status sshd` 可读取）。
- **封禁与解封**：封禁列表来自 `fail2ban-client status sshd`（当前封禁 IP 列表与计数）；其他 jail 概览来自 `fail2ban-client status`（只读）；解封命令 `fail2ban-client set sshd unbanip <ip>`，仅对格式合法且当前在封禁列表中的 IP 执行；不提供手动加封；不解封其他 jail。
- **日志**：优先读取 `/var/log/fail2ban.log` 尾部（最多 200 行，白名单路径）；不存在或不可读时经 `JournalGateway.Read` 按 unit `fail2ban.service` 读取最近日志（尽力而为，返回不可读原因）。
- **已装判定**：`fail2ban-client` 可执行存在且 `fail2ban.service` 单元存在；未安装时 jail 参数配置、解封、日志读取均给出明确的未安装提示（不返回空列表伪装正常）。
- **安装**：经 env-mgmt 系统包通道安装 `fail2ban`（任务 `fail2ban_install`）；不代配第三方源；RHEL 系需已启用 EPEL，否则任务 failed 并附原因；安装完成后不自动改写 jail 参数。

**D.4 系统用户、用户组与 sudoers.d 口径**

- **用户范围与保护**：可写对象 = 普通登录用户（UID ≥ 1000 且 < 65534）；root（UID 0）与系统账号（UID 1~999、65534）不可删除/锁定/重置密码/调整组；只读列表可展示全部用户（不返回口令哈希）。
- **创建用户**：用户名 `^[a-z_][a-z0-9_-]{0,31}$` 且不与现有用户/组冲突；默认创建家目录；登录 shell 必须 ∈ `/etc/shells`（默认 `/bin/bash` 若在清单内）；主组默认创建同名用户组，或选择已有非系统组（GID ≥ 1000）；附加组可多选且限非系统组；命令使用参数数组（`useradd` 等，R-08）。
- **删除用户**：仅普通登录用户；默认保留家目录；显式勾选删除家目录须额外确认并警示；存在活动登录会话时提示风险；删除后同名组处理按系统行为如实呈现（不自动清理非空组）。
- **锁定/解锁**：`usermod -L` / `usermod -U`（或等价参数数组命令）；锁定状态从 `/etc/shadow` 字段前缀派生布尔；不强制断开已有会话。
- **密码重置**：`chpasswd` 标准输入 `username:password`（不经 argv、不进环境变量）；密码 8~128 字符、不含换行与 NUL、两次输入一致校验由前端与服务端各做一次；不回显、不落日志、不落审计 detail、不落库、不写前端持久化；密码本身不出现在任何响应与错误消息中。
- **用户组**：只写 GID ≥ 1000 的非系统组；组名白名单同创建用户规则（`^[a-z_][a-z0-9_-]{0,31}$`）；删除要求无成员且非任何用户的主组；成员增删限普通登录用户与非系统组；命令参数数组（`groupadd` / `groupdel` / `gpasswd -a|-d`）。
- **sudoers.d**：全量文件只读展示（文件名、是否面板管理、授权摘要）；面板管理文件命名 `dougong-user-<name>` / `dougong-group-<name>`（`^[a-z][a-z0-9_-]{0,31}$`），首行 `# dougong: managed sudoers`；授权项结构 `{principalType: user|group, principal, commands: ALL | [绝对路径命令 ≤16 条], nopasswd: bool}`，渲染为 `<principal> ALL=(ALL) [NOPASSWD:] <commands>`；写回链：备份 `{面板数据目录}/security-backup/sudoers/<时间戳>/` → 临时文件（0600）→ `visudo -cf <临时文件>` → 原子替换 → `visudo -c` 全量校验 → 失败恢复备份并报错；删除前备份并校验全量；外部维护的文件只读不可改；不编辑 `/etc/sudoers` 主文件。

**D.5 安全基线巡检项清单与一键修复口径**

| # | 项标识 | 名称 | 只读判定口径 | 状态映射 | 可一键修复 / 修复动作 |
|---|--------|------|-------------|---------|----------------------|
| 1 | `empty_password` | 空口令账号 | 解析 `/etc/shadow`：存在可登录账号（含 root）口令字段为空 | 存在 → `risk`；无 → `pass`；不可读 → `unknown` | 否（指引去系统用户重置密码） |
| 2 | `uid_zero_extra` | 多余 UID 0 账号 | `/etc/passwd` 中 UID=0 且用户名 ≠ root 的账号 | 存在 → `risk`；无 → `pass` | 否（提示人工核查） |
| 3 | `root_ssh_login` | root SSH 登录 | `sshd -T` 的 `PermitRootLogin` 生效值 | `yes` → `risk`；`no` / `prohibit-password` / `forced-commands-only` → `pass`；sshd 不可用 → `unknown` | 是：写 `PermitRootLogin prohibit-password`（复用 S-103-02） |
| 4 | `password_auth_enabled` | SSH 密码登录 | `sshd -T` 的 `PasswordAuthentication` 生效值（证据附是否存在可用公钥） | `yes` → `risk`；`no` → `pass`；不可用 → `unknown` | 是：写 `PasswordAuthentication no`（复用 S-103-02） |
| 5 | `permit_empty_passwords` | SSH 允许空口令 | `sshd -T` 的 `PermitEmptyPasswords` 生效值 | `yes` → `risk`；`no` → `pass`；不可用 → `unknown` | 是：写 `PermitEmptyPasswords no`（复用 S-103-02） |
| 6 | `max_auth_tries` | SSH 最大认证尝试次数 | `sshd -T` 的 `MaxAuthTries` 生效值 | `> 6` → `info`（建议 ≤6）；`≤ 6` → `pass`；不可用 → `unknown` | 否（可在 SSH 安全项编辑中调整） |
| 7 | `ssh_port` | SSH 端口 | `sshd -T` 的 `Port` 生效值 | `22` → `info`（建议评估非默认端口）；≠22 → `pass`；不可用 → `unknown` | 否（改端口走 SSH 安全项编辑并强确认） |
| 8 | `open_ports_firewall` | 开放端口与防火墙对照 | 经 firewall 只读 OHS 取监听端口与放行对照（含 SSH 端口）：防火墙未启用或存在未受放行保护的公网监听端口 | 存在暴露 → `risk`；全部受保护 → `pass`；防火墙无后端/不可读 → `info` / `unknown` | 否（指引去防火墙模块） |
| 9 | `security_updates` | 待更新安全补丁 | 安全更新数量（安全更新口径见 D.6） | `> 0` → `risk`（附数量）；`= 0` → `pass`；检查失败 → `unknown` | 否（指引去「安全更新」页签，安装需强确认） |
| 10 | `selinux_apparmor` | SELinux/AppArmor 状态 | `getenforce` / AppArmor 启用状态（尽力而为） | SELinux Enforcing 或 AppArmor 启用 → `pass`；SELinux Permissive 或 AppArmor complain → `info`；SELinux Disabled 或 AppArmor 未启用 → `risk`；无法检测 → `unknown` | 否（仅提示） |
| 11 | `fail2ban_status` | fail2ban 登录防护 | 安装态、运行态、sshd jail `enabled` | 已装且运行且 sshd jail 启用 → `pass`；已装但 sshd jail 未启用或服务未运行 → `risk`；未装 → `risk`（附安装指引） | 已安装时：是（启用 sshd jail 复用 S-104-02，服务未运行则启动 fail2ban.service）；未安装：否（指引去登录防护页签安装） |
| 12 | `authorized_keys_permission` | 公钥目录与文件权限 | 遍历可管理用户（root + 普通用户）中存在 `.ssh` 或 `authorized_keys` 的路径：权限非 700/600、属主不符或存在符号链接 | 发现不合规 → `risk`（列出用户与问题）；全部合规或无文件 → `pass`；不可读 → `unknown` | 权限/属主不合规：是（复用 S-103-03 修正）；符号链接：否（仅提示人工处理） |

- **扫描纪律**：实时只读扫描；不修改系统；不落库、不缓存、不定时、无历史；重复扫描幂等；依赖缺失/不支持时按 `unknown` 如实呈现，不报错阻断整体结果；逐项输出 `{id, name, status, evidence, suggestion, fixable, fixAction?}`，顶层汇总 `{risk, info, pass, unknown, scannedAt}`（字段命名见 server-security-api.md §4.5）。
- **一键修复**：仅管理员；提交前列出将修复项、预期变更与影响并强确认；仅接受状态为 `risk`/`info` 且 `fixable=true` 的项；逐项调用对应写回管线并记录逐项结果（成功/失败/回滚）；失败项如实报告；完成后自动重新扫描并返回最新结果；写审计。

**D.6 系统安全更新口径**

- **包管理器**：apt（Debian/Ubuntu）与 dnf（RHEL 9 系），经 env-mgmt 系统包通道探测；yum 回退按通道探测结果处理；其他/不可用如实提示。
- **安全更新判定**：apt——读取可升级清单（只读命令），对每个候选包经 `apt-cache policy <pkg>` 判定候选版本来源套件名以 `-security` 结尾（或 Origin 为 `Debian-Security` / Ubuntu 安全源）标 `security=true`；dnf——`dnf check-update --security -q`（退出码 100 表示有可用更新，按正常结果处理）列出的包标 `security=true`；接口仅返回 `security=true` 条目，另返回 `otherUpgradableCount`（非安全可升级数量提示）。
- **索引刷新**：默认只读本机软件源索引、不联网；管理员可显式「刷新软件源索引」（apt-get update / dnf makecache，经 env-mgmt 系统包通道；用户主动联网属 R-09 例外语义；不自动/不定时）。
- **安装**：仅允许安装本次安全更新列表内的包名（服务端重新校验包名白名单，防注入）；经 env-mgmt 系统包通道 `InstallSystemPackages`（apt 非交互 + `--force-confdef --force-confold` 沿 envpack 先例；dnf `-y`；参数数组 R-08）；异步任务 `security_update_install`（全机单在途互斥）；强确认列出包名与版本 + 风险提示（系统包更新不可自动回滚、可能影响运行中服务、不自动重启系统/服务）；不自动重启。
- **重启需求提示**：Debian/Ubuntu 检查 `/var/run/reboot-required` 存在 → `rebootRequired=true`；RHEL 尽力执行 `dnf needs-restarting -r`（退出码 1 表示需要重启；工具缺失则略过）；结果写入任务结果摘要并在页面提示，不自动执行重启。
- **结果与剩余**：任务终态后重新检查安全更新列表并返回剩余数量；失败时如实返回任务失败原因与输出尾部摘要。

**D.7 持久化、备份、权限与审计要点**

- **持久化**：仅新增 `security_task` 表（迁移 **050**，纯建表、无种子行；字段轮廓：`id`、`action`〔`fail2ban_install` / `security_update_install`〕、`package_names`〔JSON〕、`status`〔`pending` / `running` / `succeeded` / `failed`〕、`output_tail`、`error`、`result`〔JSON：已装包、重启提示等〕、`requested_by`、`created_at`、`started_at`、`finished_at`、`updated_at`；全机单在途部分唯一索引 `WHERE status IN ('pending','running')`；精确 DDL 与索引名以 server-security-api.md §5.3 为准〔迁移 050〕）；除此之外零面板表（系统实况/配置文件为事实源；巡检不落库；备份为文件事实源）。
- **备份保留**：`{面板数据目录}/security-backup/{sshd,ssh,fail2ban,sudoers}/<时间戳>/<文件名>`（目录 0700 / 文件 0600）；每目标文件保留最近 20 份，写入时裁剪最旧；不提供面板内手动恢复历史备份的界面（自动回滚保障，备份供排障与人工回退；D4 未提供历史备份恢复界面，定稿）。
- **权限目录增量（B.1 已同步，api-account-auth.md v2.14）**：`security.view`（分组「服务器安全 / Server Security」；类别 view；非保留；中文名「查看服务器安全配置、状态、巡检与任务」；无蕴含）；`security.manage`（类别 manage；非保留；中文名「管理服务器安全：SSH 配置、公钥、fail2ban、系统用户与授权、巡检修复、安全更新」；蕴含 `security.view`）；权限目录 40→42（view 16→17 / manage 15→16 / sensitive 9 不变）；内置 readonly 16→17 查看键；读接口 `RequirePerm(security.view)`、写接口 `RequirePerm(security.manage)` + CSRF；菜单 Permission `security.view`。
- **审计动作码清单（23 码定稿；已登记 api-account-auth.md v2.14 §3.4 审计字典；detail 不含敏感值）**：

| 建议动作码 | 触发 | object_type 建议 |
|-----------|------|-----------------|
| `sshd_config_updated` | SSH 安全项保存成功（含回滚结果与变更键） | `sshd_config` |
| `ssh_key_added` / `ssh_key_deleted` | 公钥添加 / 删除（仅类型、指纹、注释、用户） | `ssh_authorized_key` |
| `ssh_key_permission_fixed` | 公钥目录/文件权限修正 | `ssh_authorized_key` |
| `fail2ban_jail_updated` | sshd jail 参数保存（含回滚结果） | `fail2ban_jail` |
| `fail2ban_service_changed` | fail2ban 启动/停止/重启/自启变更 | `fail2ban_service` |
| `fail2ban_ban_removed` | 解封 sshd jail 的 IP | `fail2ban_ban` |
| `system_user_created` / `system_user_deleted` | 系统用户创建 / 删除 | `system_user` |
| `system_user_locked` / `system_user_unlocked` | 用户锁定 / 解锁 | `system_user` |
| `system_user_password_reset` | 用户密码重置（绝不含密码） | `system_user` |
| `system_group_created` / `system_group_deleted` | 用户组创建 / 删除 | `system_group` |
| `system_group_member_added` / `system_group_member_removed` | 组成员添加 / 移除 | `system_group` |
| `sudo_grant_created` / `sudo_grant_updated` / `sudo_grant_deleted` | sudoers.d 授权项创建 / 更新 / 删除（含回滚结果） | `sudo_grant` |
| `security_check_fixed` | 巡检项一键修复（逐项结果） | `security_check` |
| `security_update_index_refreshed` | 显式刷新软件源索引（必写审计；api §4.6.2） | `system_package_index` |
| `security_task_created` / `security_task_finished` | 安全变更任务受理 / 终态（含动作、状态、失败原因摘要） | `security_task` |

- **错误码族 `SEC_001~044` 已定稿（server-security-api.md §3.4）**：共 44 码（全局唯一；鉴权/CSRF/越界复用 AUTH_001/002/003/008、限流复用 RATE_LIMITED），典型场景包括平台不支持（SEC_002）、sshd 未安装（SEC_013）、SSH 配置校验失败已回滚（SEC_007）、SSH 重载失败已回滚（SEC_008）、生效不一致已回滚（SEC_009）、回滚失败（SEC_010）、防锁死拒绝（SEC_011/012）、公钥格式无效 / 重复 / 路径异常（SEC_014~017）、fail2ban 未安装 / 未运行 / 命令失败（SEC_018~020）、封禁 IP 不存在（SEC_021）、用户受保护 / 已存在 / 不存在（SEC_023~025）、组受保护 / 非空 / 已存在（SEC_027~030）、sudo 授权校验失败已回滚（SEC_007）、巡检项不可修复（SEC_035）、系统包通道不可用（SEC_036）、安全更新为空（SEC_039）、任务互斥（SEC_041）、任务不存在（SEC_042）、参数校验失败（SEC_001 字段级 `data.fields`）等。
- **枚举池定稿 7 项（D1 登记 → D2 定稿 5 项 + D3 新增定稿 2 项）**：`ssh_permit_root_login`（yes / no / prohibit-password / forced-commands-only）、`ssh_key_type`（ssh-ed25519 / ssh-rsa / ecdsa-sha2-nistp256 / ecdsa-sha2-nistp384 / ecdsa-sha2-nistp521 / sk-ssh-ed25519@openssh.com / sk-ecdsa-sha2-nistp256@openssh.com）、`security_check_status`（pass / info / risk / unknown）、`security_task_action`（fail2ban_install / security_update_install）、`security_task_status`（pending / running / succeeded / failed）、`security_check_fix_result`（succeeded / failed / skipped / manual）、`security_task_package_result`（succeeded / failed / skipped）；包管理器族复用既有 `package_manager_family`（apt / dnf / yum），不新增。

## 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-26 | 初始生成：将 BA v1.0 的 7 个 L3 按 DDD 归类为核心业务域（安全变更任务执行 C-18：2 个功能子模块，C-18-01 机制型 / C-18-02 UI 型）与支撑业务域（SSH 安全防护 S-103 含 3 子模块、fail2ban 登录防护 S-104 含 4 子模块、Linux 系统用户管理 S-105 含 3 子模块、用户组与 sudo 授权管理 S-106 含 2 子模块、安全基线巡检 S-107 含 2 子模块、系统安全更新 S-108 含 2 子模块），共 18 个功能子模块（UI 型 17、机制型 1）；标注用户类型（管理员 / 只读用户；无访客面）与各最末级子模块调用关系；落定配套编码（C-18、S-103~S-108、迁移 050）与 5 项跨模块待同步契约（附录B.2 B.1~B.5）；附录A 机制型映射、附录B 跨模块契约/边界/D1 口径/D0 §6 十项落定对照、附录C 待复核清单、附录D 关键设计口径（D.1~D.7）；应用架构树同步 |
| v1.0（Gate 1 WARN 自动修复轮，不升版本） | 2026-12-26 | Gate 1 第 1 轮 WARN 自动修复：①旧未定稿措辞回填为已落定结果（`SEC_001~044`、D-01~D-27、23 审计码、7 项枚举定稿、7 页签、图标 `shield`、`SECURITY_SSH_DEFAULTS`、`ReloadUnit`/`SystemPackageGateway` 方法签名）；②附录B.2（B.1~B.5 已同步，提供方文档版本登记）与跨模块引用行同步；③附录C 注明 2026-12-26 用户睡前授权临时规则自动确认（⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认，原默认文字保留）；④附录D 错误码/枚举/审计/持久化/备份条款按 D3/D4 落定结果回填 |
