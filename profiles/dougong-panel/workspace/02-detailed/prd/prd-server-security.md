# 斗拱面板 服务器安全（server-security）PRD

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 已定稿（D2 初始生成；⚠️A1~A18 为设计默认——**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认**；D3/D4 已落定，Gate 1 WARN 修复轮已回填待对齐 1~5） |
| 最后更新 | 2026-12-26（**Gate 1 WARN 自动修复轮（W-01~W-10）**：待对齐-1~5 状态列回填为已落定/已同步/已确认；下游路径改 `server-security-api.md` 与 `interaction/{admin,readonly}/server-security/server-security.md`；跨业务域集成、本次变更影响范围与说明按 D3/D4 落定结果回填（41 接口、SEC_001~044、D-01~D-27、23 审计码、7 项枚举定稿、7 页签、两步强确认、2s 轮询、图标 shield、B.1~B.5 已同步）；⚠️A1~A18 按用户睡前临时规则自动确认；见更新记录）；2026-12-26（v1.0 初始生成：基于 D0 澄清报告 d0-clarification-server-security-2026-12-26.md（Q1~Q8 用户结论）与 D1 三文档 v1.0（business-arch-server-security.md / application-arch-server-security.md / function-list-server-security.md；⚠️A1~A18）成文；FR-01~18 覆盖 AA 全部 18 个子模块（机制型 1：FR-01；UI 型 17：FR-02~18）；PRD 完备性检查通过（G 5/5、T 适用 8/8〔T3/T5 N/A 有据〕、N 4/4）；DDD 领域建模同步落盘 domain-model.md v1.40：新增 server-security 支撑域（第 18 个业务域）+ 1 聚合根 security_task（迁移 050，纯建表，状态机 security_task_status）+ 1 域内对象-实体 安全任务包结果 + 9 投影实体（SSH 安全项 / SSH 公钥条目 / fail2ban jail / fail2ban 封禁条目 / 系统用户 / 系统用户组 / sudo 授权项 / 安全基线巡检项 / 安全更新包条目）+ 无子流程 + 无关联领域对象 + 1 状态机；枚举 7 项定稿（5 项 D2 + 2 项 D3；ssh_permit_root_login / ssh_key_type / security_check_status / security_task_action / security_task_status）；迁移 050 新增 security_task；跨模块 B.1~B.5 5 项待同步项） |
| 输入 | D0 澄清报告 d0-clarification-server-security-2026-12-26.md（Q1~Q8）、D1 三文档 v1.0（⚠️A1~A18）、domain-model.md v1.40（本轮同步）、枚举池 04-business-enum.md（5 项 D1 枚举经 D2 定稿、另 2 项 D3 新增定稿）、既有模块文档与契约（api-firewall.md / api-service-mgmt.md / api-env-mgmt.md / api-account-auth.md / api-panel-core.md；firewall / service-mgmt / env-mgmt / account-auth / panel-core / terminal / migration 文档）、代码根实况（`backend/internal/adapter/{sysd,envpack,sysuser,firewallx}`、`backend/internal/service/auth/permissions.go`（40 键权限目录）、`backend/internal/store/migrations/` 至 049）、idea.md §3/§4.1/§5.4（R-03/R-06/R-08/R-09/R-14/ADR-008/ADR-018/ADR-026/ADR-027/ADR-044） |
| 下游 | D3 API 设计（02-detailed/api/server-security-api.md v1.0：41 接口〔读 15 GET / 写 26 POST〕、SEC_001~044、D-01~D-27、审计动作码 23 码、security_task DDL 迁移 050、OHS 契约 B.1~B.5 已同步、前端调用契约 `server-security-frontend-contract.md` v1.0）、D4 交互设计（02-detailed/interaction/admin/server-security/server-security.md 与 02-detailed/interaction/readonly/server-security/server-security.md：`/security` 单页 7 页签、两步强确认、任务 2s 轮询、只读负空间） |

## 第一部分：业务目标（G1）

为斗拱面板新增**服务器安全（server-security）**模块（2026-12-26 D0 需求澄清，用户原话「现在面板功能里有做 ssh 安全防护这块吗（ssh 端口、密钥、fail2ban 等）以及服务器系统安全管理这块？」）。入口前实查确认：面板既有的防火墙（`/firewall`）、服务管理（`/services`）、Web 终端（`/terminal`，仅只读列出系统登录用户）等相邻能力并不覆盖 SSH 服务端安全配置、`authorized_keys` 公钥管理、fail2ban 登录防护、Linux 系统用户/用户组/sudo 授权/密码管理、安全基线巡检与加固、系统安全更新——这些均为空白；而面板自身安全（账号、会话、权限、审计、TOTP、HTTPS、安全入口、限流）属于「面板安全」而非「服务器系统安全」。

用户八项澄清拍板（D0，2026-12-26）：

- **Q1 / Q2 模块与范围**：启动新模块 `server-security`（服务器安全），四类范围全选——① SSH 安全防护；② fail2ban 登录防护；③ Linux 系统用户与权限；④ 安全巡检与加固（含系统安全更新）；
- **Q3 SSH 配置与公钥管理程度**：**结构化编辑 + 校验回滚**——管理常用安全项（端口、PermitRootLogin、PasswordAuthentication、PubkeyAuthentication、PermitEmptyPasswords、MaxAuthTries、AllowUsers/DenyUsers 等），优先写 drop-in 并兼容 Include；改前备份、`sshd -t` 校验失败自动回滚、重载前检查防火墙放行与当前连接防锁死；`authorized_keys` 公钥管理（指纹/注释查看、粘贴公钥、删除、权限校验，不显示私钥）；
- **Q4 Linux 系统用户与权限程度**：**用户/组/sudo/密码管理**——查看/创建/删除 Linux 系统用户（家目录、登录 shell）、锁定/解锁、用户组维护、`sudoers.d` 授权项管理、重置密码（stdin 传入、不落日志不回显）；全部管理员 + 强确认 + 审计；
- **Q5 fail2ban 边界**：**sshd jail 基础管理**——安装（经 env-mgmt 包管理器通道或检测已装）/启停、sshd jail 参数（enabled / maxretry / findtime / bantime / ignoreip）、封禁列表查看与解封、状态与日志；不做自定义 filter / jail；
- **Q6 安全巡检与加固程度**：**巡检 + 修复 + 安全更新**——安全基线巡检（空口令、多余 UID 0、root SSH 登录、密码登录、SSH 端口、开放端口与防火墙对照、待更新安全补丁、SELinux/AppArmor 状态、fail2ban 状态等）+ 逐项结果与一键修复（仅安全项）+ 系统安全更新列表与强确认安装（apt/dnf，不自动重启）；
- **Q7 / Q8 执行方式与阶段**：工作流模式、默认计划、Gate WARN 暂停等确认；D1 → D2 → D3 → D4 → Gate 1 → 后端∥前端代码 → 构建门禁 → Gate 2 → 交付报告。

本模块作为新增的第 **18** 个业务模块（业务架构聚合视图第 17 个业务域、domain-model 第 18 个业务域；INDEX 模块名 `server-security`）负责同机 Linux 服务器上的 SSH 安全防护、fail2ban 登录防护、Linux 系统用户与权限治理、安全基线巡检与加固/系统更新。业务目标：把「手改 sshd 配置、改坏可能连不上」「手工维护 authorized_keys 权限」「暴力破解无封禁观测」「系统账户与 sudo 授权分散」「安全基线靠人工逐项核查」「安全补丁靠登录系统更新」这些高风险、易出错的服务器安全运维动作，收敛为面板内**有备份、有校验、可回滚、有强确认、有审计、只读面脱敏**的安全能力；同时不重复造轮子——防火墙规则增删仍归 firewall、systemd 单元操作复用 service-mgmt 共享适配层、包安装/升级经 env-mgmt 系统包通道、面板鉴权/权限/审计归 account-auth、菜单路由挂载归 panel-core。

**安全底线与产品定位（不可妥协）**：① 仅具备管理权限者（`security.manage`，默认内置 admin）可写；只读用户（`security.view`）可查看全部只读视图但写入口隐藏且服务端拒绝（ADR-018）；访客不可访问；② 全部变更写审计（R-03；对象、动作、结果；不含口令/密码/公钥原文/私钥等敏感值）；③ 外部命令一律参数数组（R-08；禁止 `sh -c` 拼接用户输入）；仅白名单路径读写（`/etc/ssh/sshd_config`、`/etc/ssh/sshd_config.d/*.conf`、`authorized_keys`、`/etc/fail2ban/jail.d/*.local`、`/etc/sudoers.d/*`、`/var/log/fail2ban.log` 等），防路径穿越与符号链接逃逸；④ 文件写入统一「备份 → 临时原子写 → 校验（`sshd -t` / `fail2ban-client -t` / `visudo -c`）→ 失败自动回滚 → reload」管线；写操作互斥、幂等、可追溯；⑤ 敏感数据零回显零落库——永不返回 `/etc/shadow` 口令哈希、私钥、公钥原文；密码不回显、不落日志、不落审计明细、不落库；⑥ 防锁死——改端口/关闭密码或公钥登录/关闭 root 登录/允许空口令须强确认并提示当前会话风险，只读检查防火墙放行与 SELinux 端口标签（不自动修改），硬拒绝同时关闭密码与公钥登录；⑦ 不自动重启系统或服务；系统安全更新不可自动回滚并须风险提示；⑧ 零遥测（R-09）——除管理员显式「刷新软件源索引」（经 env-mgmt 系统包通道，用户主动联网）外不发起外部请求；⑨ 示例仅 `example.com` / `203.0.113.10`，不写真实服务器信息；⑩ 不自动 commit / push / release。

与既有模块的分界（D1 AA 附录B）：SSH 安全项编辑/公钥管理归本模块（规则增删归 firewall，只读查询放行状态；服务重载/重启经 service-mgmt）；fail2ban sshd jail 参数/封禁解封/状态日志/安装启停归本模块（包安装经 env-mgmt 系统包通道）；Linux 系统用户/用户组/sudoers.d/密码归本模块；安全基线巡检与一键修复归本模块；系统安全更新检查与安装归本模块（实际包安装经 env-mgmt）；安全变更任务台账（`security_task`，迁移 050）与后台执行归本模块 C-18；面板账号/会话/权限/审计与安全入口归 account-auth / panel-core；菜单与路由挂载由 panel-core 承载（本模块登记菜单项）。服务对象：**管理员（admin）**执行全部安全配置与变更；**只读用户（readonly）**查看全部只读视图（敏感字段脱敏）；**无访客面**（全部功能位于登录会话之后）。

**v1.0 交付边界与落定结果（Gate 1 WARN 修复轮回填）**：本 PRD 为 `server-security` 新模块首次 D2 成文；D3/D4 已落定并回填：API 路径三段式 `/security/{resource}/{action}` 共 41 接口（读 15 GET / 写 26 POST）、错误码 `SEC_001~044`（复用 AUTH_001/002/003/008、RATE_LIMITED）、设计决策 D-01~D-27、23 个审计动作码、迁移 050 `security_task` DDL、B.1~B.5 跨模块契约（提供方 API 文档已同步登记）、前端调用契约 `server-security-frontend-contract.md` v1.0；D4 为 `/security` 单页 7 页签（ssh / fail2ban / users / sudo / check / updates / tasks）、两步强确认（首次不带 `confirmDanger` → `SEC_004` → 确认弹层展示 `risks` → 带 `confirmDanger:true` 重试）、任务 2s 轮询、只读负空间、图标 `shield`；⚠️A1~A18 与 7 项交互确认默认、D4 自行裁定默认按 2026-12-26 用户睡前授权临时规则自动确认（全部按默认口径确认）。本 PRD 定义功能需求、业务规则、状态流转、查询与非功能约束与验收锚点。

## 第二部分：功能范围（G2）

**IN（做什么）**：

| # | 能力 | 依据 |
|---|------|------|
| 1 | SSH 环境识别与生效配置查看（UI）：平台/sshd 安装探测、服务单元自动解析（`sshd.service` / `ssh.service`）与运行/自启状态、主配置与 Include（`/etc/ssh/sshd_config.d/*.conf`）解析、`sshd -T` 读取 12 项受管安全项生效值、主配置与已包含 drop-in 只读原文、平台不支持/未安装如实提示 | D1 AA S-103-01 / FR-03 / ⚠️A1 / ⚠️A18 |
| 2 | SSH 安全项结构化编辑（UI）：12 个受管安全项（Port / PermitRootLogin / PasswordAuthentication / PubkeyAuthentication / PermitEmptyPasswords / MaxAuthTries / MaxSessions / LoginGraceTime / ClientAliveInterval / ClientAliveCountMax / AllowUsers / DenyUsers）结构化编辑；drop-in 优先 `/etc/ssh/sshd_config.d/00-dougong.conf`、无 Include 回退主配置受控块；备份（`{面板数据目录}/security-backup/sshd/<时间戳>/`，每文件保留最近 20 份）→ 临时原子写 → `sshd -t` 校验 → 失败自动回滚 → reload 优先（`ReloadUnit`）/失败回退 restart → `sshd -T` 生效值复核；防锁死（端口占用/面板端口冲突、防火墙放行只读检查、SELinux 端口标签只读检查、当前 SSH 活跃会话提示、高风险强确认、硬拒绝密码与公钥同时关闭、无公钥关闭密码登录强警示）；不自动断开会话、不自动改防火墙/SELinux；写操作互斥、幂等、审计 | D1 AA S-103-02 / FR-04 / ⚠️A2~A4 |
| 3 | SSH 访问公钥管理（UI）：root 与普通登录用户（UID 1000~65533）`~/.ssh/authorized_keys`——查看公钥类型 / SHA256 指纹 / 注释（不返回公钥原文、永不接触私钥）、粘贴添加（类型白名单、拒绝 options 与证书、同指纹判重）、按指纹删除、权限校验与修正（`.ssh` 700 / `authorized_keys` 600 / 属主；拒绝符号链接）；改前备份；不做密钥生成/私钥托管/导出/导入文件 | D1 AA S-103-03 / FR-05 / ⚠️A5 |
| 4 | fail2ban 安装与启停（UI）：已装探测（可执行 + 服务单元）；未装经 env-mgmt 系统包通道安装（异步任务 `fail2ban_install`，不代配第三方源，RHEL 需 EPEL 否则如实报错）；启动/停止/重启/开机自启经 SysdGateway（`fail2ban.service`）；安装后不自动改写 jail 参数 | D1 AA S-104-01 / FR-06 / ⚠️A7 |
| 5 | sshd jail 参数配置（UI）：`enabled` / `maxretry`（1~20）/ `findtime`（60~31536000 秒）/ `bantime`（60~31536000 秒）/ `ignoreip`（IP/CIDR ≤64 项）；落点 `/etc/fail2ban/jail.d/99-dougong-sshd.local`（`[sshd]` 段）；备份 → 原子写 → `fail2ban-client -t` 校验 → 失败回滚 → 重启 `fail2ban.service`；不做自定义 filter/jail 编辑；不编辑其他 jail 配置 | D1 AA S-104-02 / FR-07 / ⚠️A6 |
| 6 | 封禁列表查看与解封（UI）：sshd jail 当前封禁 IP 列表与其他 jail 只读概览；对 sshd jail 的指定 IP 解封（校验格式与确实在封禁列表）；不提供手动加封、不解封其他 jail | D1 AA S-104-03 / FR-08 / ⚠️A6 |
| 7 | fail2ban 运行状态与日志查看（UI）：安装/运行/自启状态、版本、全部 jail 列表与计数、日志尾部（优先 `/var/log/fail2ban.log` ≤200 行，回退 JournalGateway `fail2ban.service`） | D1 AA S-104-04 / FR-09 / ⚠️A7 |
| 8 | Linux 系统用户列表与详情查看（UI）：UID/GID、家目录、登录 shell、锁定/空口令派生布尔、所属组、sudo 来源摘要、SSH 公钥指纹摘要、当前登录会话/最后登录（尽力而为）；搜索与筛选；不返回口令哈希 | D1 AA S-105-01 / FR-10 / ⚠️A8 |
| 9 | Linux 系统用户创建与删除（UI）：创建普通登录用户（用户名白名单、家目录默认创建、shell 来自 `/etc/shells`、主组默认同名组或已有非系统组、附加组限非系统组）；删除普通登录用户（默认保留家目录，勾选删除家目录额外确认）；root 与系统账号保护；强确认 + 审计 | D1 AA S-105-02 / FR-11 / ⚠️A8 |
| 10 | 用户锁定解锁与密码重置（UI）：`usermod -L/-U` 锁定/解锁普通用户；`chpasswd` 标准输入重置密码（8~128 字符、不回显、不落日志、不落审计明细、不落库、不落前端持久化）；不强制断开已有会话；root/系统账号保护；强确认 + 审计 | D1 AA S-105-03 / FR-12 / ⚠️A8 / ⚠️A12 |
| 11 | 用户组查看与维护（UI）：用户组列表、创建/删除非系统组（GID ≥ 1000；删除要求无成员且非任何用户主组）、成员增删（限普通用户与非系统组）；系统组只读；审计 | D1 AA S-106-01 / FR-13 / ⚠️A9 |
| 12 | sudoers.d 授权项管理（UI）：`/etc/sudoers.d` 全量文件只读展示（标注面板管理/外部维护）；面板管理文件（首行 `# dougong: managed sudoers`、命名 `dougong-user-<name>` / `dougong-group-<name>`）结构化授权（主体 + 命令范围 ALL 或绝对路径命令 ≤16 条 + NOPASSWD）；备份 → 临时文件 `visudo -cf` → 原子替换 → `visudo -c` 全量校验 → 失败恢复备份；不编辑 `/etc/sudoers` 主文件；外部文件只读；审计 | D1 AA S-106-02 / FR-14 / ⚠️A9 |
| 13 | 安全基线巡检扫描（UI）：12 项实时只读扫描（`empty_password` / `uid_zero_extra` / `root_ssh_login` / `password_auth_enabled` / `permit_empty_passwords` / `max_auth_tries` / `ssh_port` / `open_ports_firewall` / `security_updates` / `selinux_apparmor` / `fail2ban_status` / `authorized_keys_permission`）；逐项状态（pass / info / risk / unknown）+ 证据 + 建议 + 是否可修复 + 汇总；不落库、不缓存、不自动/不定时、无历史；依赖缺失降级 unknown | D1 AA S-107-01 / FR-15 / ⚠️A10 / ⚠️A18 |
| 14 | 巡检项一键修复（UI）：5 类可修复项（`root_ssh_login` → prohibit-password、`password_auth_enabled` → no、`permit_empty_passwords` → no、`fail2ban_status` 已装且 sshd jail 未启用 → 启用并按需启动服务、`authorized_keys_permission` → 修正 700/600/属主）；强确认 → 逐项复用写回管线修复 → 自动复扫；不可修复项只提示指引；审计 | D1 AA S-107-02 / FR-16 / ⚠️A10 |
| 15 | 安全更新检查与列表（UI）：识别包管理器（apt / dnf）；按安全更新口径列出待更新安全包（包名 / 当前版 / 候选版 / 来源）与其他可升级数量；默认只读本机软件源索引不联网；管理员可显式「刷新软件源索引」（经 env-mgmt 系统包通道，用户主动联网）；只读不安装 | D1 AA S-108-01 / FR-17 / ⚠️A11 / ⚠️A18 |
| 16 | 安全更新安装（UI）：勾选或全部安全更新 → 强确认（列出包与版本 + 风险提示：不可自动回滚、可能影响运行中的服务、不自动重启）→ 提交 `security_update_install` 安全变更任务（全机单在途互斥）→ 后台经 env-mgmt 系统包通道安装 → 结果与重启需求提示 → 刷新剩余安全更新；不自动重启系统或服务；审计 | D1 AA S-108-02 / FR-18 / ⚠️A11 / ⚠️A13 |
| 17 | 安全变更任务受理与执行（机制）：`security_task` 台账（迁移 050，纯建表）；动作 `fail2ban_install` / `security_update_install`；状态机 pending → running → succeeded / failed（终态不可逆，重新发起 = 新任务）；全机同一时刻至多一个在途任务（部分唯一索引互斥）；面板重启在途任务置 failed 并标注中断；输出尾部（脱敏限长）、逐包结果、失败原因、重启需求提示；受理与终态审计；不做任务取消 | D1 AA C-18-01 / FR-01 / ⚠️A13 |
| 18 | 安全变更任务跟踪（UI）：任务列表（动作/状态/发起人/时间/包数量/结果摘要）与任务详情（时间线、包清单、逐包结果、输出尾部、失败原因、重启提示）；两角色可看；只读 | D1 AA C-18-02 / FR-02 / ⚠️A13 |
| 19 | 跨模块契约与权限/菜单登记：account-auth 权限键 `security.view` / `security.manage`（权限目录 40→42；内置 readonly 16→17）与审计动作码字典；panel-core 菜单 `/security`（Permission `security.view`、Order 710、Visibility [admin, readonly]）与路由；firewall 只读端口放行查询 OHS；service-mgmt SysdGateway 复用 + 新增 `ReloadUnit` + JournalGateway；env-mgmt 系统包通道 OHS；已于 2026-12-26 在提供方 API 文档同步登记（B.1~B.5 已同步）；菜单图标 `shield`、Order 710 | D1 AA 附录B.2 / 4.8 / ⚠️A14 |

**OUT（不做什么）**：

| # | 事项 | 归属 / 依据 |
|---|------|-----------|
| 1 | SSH 客户端、远程连接管理、跨机批量 SSH、堡垒机 | 不做（D0 边界；只管理同机 sshd） |
| 2 | SSH 私钥生成、私钥托管/导出、导入公钥文件、批量导入 | 不做（⚠️A5；仅粘贴单行公钥） |
| 3 | fail2ban 自定义 filter / 自定义 jail 文件编辑；非 sshd jail 的配置与解封；手动加封 IP | 不做（⚠️A6；其他 jail 仅只读展示状态与计数） |
| 4 | PAM / LDAP / AD / SSSD 集成；系统用户配额/磁盘配额联动；系统登录认证改造 | 不做（D0 边界） |
| 5 | `/etc/sudoers` 主文件编辑；外部维护的 sudoers.d 文件改写 | 不做（⚠️A9；外部文件只读） |
| 6 | 自动增删防火墙规则；自动修改 SELinux 标签 | 不做（⚠️A4；仅只读检查与提示；规则增删归 firewall） |
| 7 | 自动重启系统或服务；系统更新自动回滚 | 不做（⚠️A11 / ⚠️A17；重启需求仅提示） |
| 8 | 「一键全部加固」无确认批量执行；定时巡检与巡检历史；巡检结果落库 | 不做（⚠️A10 / ⚠️A17） |
| 9 | 内核参数 sysctl 调优、文件完整性/IDS、漏洞扫描器 | 不做（D0 边界） |
| 10 | 自动断开当前 SSH 会话 | 不做（⚠️A4；仅风险提示） |
| 11 | 代配第三方软件源（apt 源 / EPEL 等） | 不做（⚠️A7；RHEL 系 EPEL 需人工预启用） |
| 12 | 任务取消 / 任务自动重试 | 不做（⚠️A13；失败重试 = 重新发起新任务） |
| 13 | 面板内手动恢复历史配置备份的界面（备份用于自动回滚与排障人工回退） | 不做（D1 AA 附录D.7；D2 可复核） |
| 14 | 修改面板自身账号、会话、角色、安全入口、HTTPS 证书 | 不做（归 account-auth / panel-core） |
| 15 | CLI 子命令（如 `dougong security ...`） | 不做（D0 默认；⚠️A17 评估无明确必要） |
| 16 | 非 Linux / 无 systemd 环境支持 | 不做（⚠️A1；明确提示/错误码） |
| 17 | 文件导出 / 数据批量导出（用户清单、巡检结果、任务日志等） | 不做（本模块无导出需求，T5 N/A） |
| 18 | 防火墙规则、systemd 服务、系统包索引/安装通道本身的治理实现 | 归 firewall / service-mgmt / env-mgmt（本模块只读查询或 OHS 消费） |
| 19 | 帮助文档模块 `help` 的更新（服务器安全功能手册、SEC_ 错误码释义等） | 后续 help 同步轮（本轮登记备注项，不代改 help 产物） |
| 20 | 自动 commit / push / release；示例使用真实服务器信息 | 不做（D0 约束；示例仅 `example.com` / `203.0.113.10`） |
| 21 | 安全更新以外的普通软件包管理 / 环境安装 | 不做（归 env-mgmt） |

## 第三部分：角色定义（G3）

| 角色 | 英文 | 职责与权限 | 获得方式 |
|------|------|-----------|---------|
| 管理员（admin） | admin | 服务器安全全部配置与变更：SSH 安全项编辑、公钥添加/删除/权限修正、fail2ban 安装/启停/参数保存/解封、系统用户创建/删除/锁定解锁/密码重置、用户组创建/删除/成员增删、sudo 授权项创建/编辑/删除、巡检项一键修复、安全更新安装与刷新软件源索引；同时可查看全部只读视图；持有 `security.manage` + `security.view` | account-auth 初始化/用户管理创建（内置 admin，权限通配，自动包含新增 `security.view` / `security.manage`） |
| 只读用户（readonly） | readonly | 查看全部只读视图：SSH 配置与生效值、配置原文、SSH 公钥（仅类型/指纹/注释/权限状态）、fail2ban 状态/日志/封禁列表/jail 参数、系统用户/用户组/sudo 授权（脱敏，不返回口令哈希）、安全基线巡检结果、安全更新列表、安全任务列表与详情；写入口隐藏且服务端拒绝（`security.manage` 判定）；持有 `security.view`（内置 readonly 16→17 查看键） | 管理员创建并指派（内置 readonly） |
| 自定义角色（拥有 `security.view`） | custom role | 与只读用户同等的查看面（由角色权限集合决定；授予 `security.manage` 则获得全部写能力，`security.manage` 自动蕴含 `security.view`；非保留权限） | account-auth 角色与权限管理创建（ADR-044） |

**角色差异边界**：全部面板接口位于 HttpOnly Cookie 会话之后（R-02），读接口按 `security.view` 守卫、写接口按 `security.manage` + CSRF 守卫（account-auth S-03-04；越界 → AUTH_008 并附缺失权限键）；菜单项 `security` 声明 `Permission: security.view`、`Visibility: [admin, readonly]`，`MenuRegistry.Tree(identity)` 按有效权限过滤；**不新增保留权限**（`security.view` / `security.manage` 均为非保留，自定义角色可选）；**无访客面**（未登录访问 `/security` 由既有前端路由守卫导向 `/login`）；敏感数据（`/etc/shadow` 哈希、私钥、公钥原文、密码）对两角色均不返回；只读用户不渲染任何写操作入口（负空间由页面与 D4 PageSpec 承载，服务端始终以 `RequirePerm(security.manage)` 强制）。

## 第四部分：功能需求明细

> 与 AA（application-arch-server-security.md v1.0）18 个功能子模块一一对应：FR-01 对应 C-18-01（机制型）、FR-02 对应 C-18-02（UI 型）、FR-03~05 对应 S-103-01~03、FR-06~09 对应 S-104-01~04、FR-10~12 对应 S-105-01~03、FR-13~14 对应 S-106-01~02、FR-15~16 对应 S-107-01~02、FR-17~18 对应 S-108-01~02；UI 型 17 个、机制型 1 个。覆盖 FL（function-list-server-security.md v1.0）管理员 18 菜单行 / 只读用户 11 菜单行。每个 FR 写清输入、处理、输出与异常路径；角色约束沿第三部分与 ⚠️A12。

### 4.1 安全变更任务执行（C-18）

| 编号 | 需求 | 主流程与规则（输入 / 处理 / 输出 / 异常路径） | 角色 / 审计 |
|------|------|-----------------------------------------------|------------|
| FR-01 | 安全变更任务受理与执行（C-18-01，机制型） | **输入**：任务请求 `{action, packageNames?, requestedBy}`（action ∈ `security_task_action`：`fail2ban_install` / `security_update_install`；`packageNames` 仅 `security_update_install` 必填；任务由 FR-06 或 FR-18 的提交触发，不单独暴露给未授权调用）。**处理**：① 受理校验（服务端权威）：action 合法；系统包通道可用（env-mgmt 系统包通道探测；不可用 → 拒绝受理、不建任务）；`fail2ban_install`：已完成安装探测（已安装 → 拒绝或幂等提示已安装，不重复建任务，D3 已定稿错误码语义）；`security_update_install`：`packageNames` 非空、去重、数量上限（D3 已定稿，建议 ≤200）、每个包名符合包名白名单正则（`^[a-z0-9][a-z0-9+.-]{0,127}$`）且属于 FR-17 当前安全更新列表（服务端重新核对，防绕过前端）；互斥判定：存在 `status IN ('pending','running')` 的 `security_task` → 拒绝并在 data 中返回在途 `taskId`（复用单一 `SEC_` 互斥错误，D3 已定稿编号）；通过后同一事务写入 `security_task`（`status=pending`，`action`、`package_names` JSON、`requested_by`、`created_at`、`updated_at`）并写审计 `security_task_created`；返回 `taskId`。② 后台 worker（独立后台上下文，不随 HTTP 请求取消）：取出 `pending` 任务 → 置 `running`（写 `started_at`、`updated_at`）→ 调用 env-mgmt 系统包通道 `InstallSystemPackages(ctx, packageNames, onOutput)`（apt 非交互 + `--force-confdef --force-confold`；dnf `-y`；参数数组 R-08；超时由通道/D3 已定稿，建议 ≥10 分钟；输出累积至 `output_tail`，限长如 16 KiB 保留尾部、脱敏）→ 记录 `result` JSON（逐包结果 `{package, currentVersion?, targetVersion?, result: succeeded/failed/skipped, error?}`、`rebootRequired` 等，D3 已定稿字段）→ 终态：全部包成功 → `succeeded`；任一失败 / 通道错误 / 包管理器非零退出 / 超时 → `failed`（`error` 摘要，不含敏感信息）→ 终态写 `finished_at`、`updated_at`，同一事务写审计 `security_task_finished`（含 action、status、包数、失败原因摘要）；成功/失败均不自动重启系统或服务。③ 重启恢复：面板启动扫描 `pending` / `running` → 置 `failed`（`error`=「面板重启中断」，如实呈现），终态写审计；不做自动重试、不做任务取消；任务台账全量保留（列表分页，D3 已定稿）。**输出**：`{taskId, action, status, packageNames?, createdAt}`（受理响应）；任务终态结果经 FR-02 呈现。**异常路径**：通道不可用 → 拒绝受理并提示；在途任务 → 拒绝（附 taskId）；包名非法/不在安全更新列表 → 校验失败（字段级 `SEC_001` fields 或 `SEC_` 校验错误，D3 已定稿）；`fail2ban` 已安装 → 不建任务；`apt`/`dnf` 非零退出或 dpkg 中断态 → 任务 `failed` + `error` + `output_tail`（提示人工处理，不伪造成功）；输出超限 → 保留尾部并标注截断；面板重启中断 → `failed` 标注「已中断」。 | 机制型（由 FR-06 / FR-18 宿主触发）；写审计 `security_task_created` / `security_task_finished` |
| FR-02 | 安全变更任务跟踪（C-18-02，UI） | **输入**：列表查询 `{action?, status?, page?, pageSize?}`；详情查询 `{taskId}`。**处理**：列表读取 `security_task` 按创建时间倒序分页（`action` / `status` ∈ 枚举池；非法筛选值 → SEC_001 字段错误）；条目含 `taskId`、`action`、`status`、`requestedBy`、`createdAt`、`finishedAt?`、`packageCount`、结果摘要（成功/失败包数、`rebootRequired`）；存在 `pending` / `running` 任务时响应带 `inFlightTaskId` 供前端提示互斥；详情含时间线（createdAt / startedAt / finishedAt）、`packageNames`、逐包结果、`outputTail`（限长脱敏）、`error`、`result`（含重启提示）；两角色可看；查看不写审计；不修改任务。**输出**：`{items, total, inFlightTaskId?}` / 任务详情 DTO（字段命名 D3 已定稿）。**异常路径**：`taskId` 不存在 → `SEC_` 任务不存在；`taskId` 非法 → SEC_001；无任务 → 空列表；分页越界 → 空列表/参数校验（D3 已定稿）；未授权 → AUTH_008；只读越权写（无写接口）→ 不存在。 | 两角色只读（ADR-018）；不写审计 |

### 4.2 SSH 安全防护（S-103）

| 编号 | 需求 | 主流程与规则（输入 / 处理 / 输出 / 异常路径） | 角色 / 审计 |
|------|------|-----------------------------------------------|------------|
| FR-03 | SSH 环境识别与生效配置查看（S-103-01，UI） | **输入**：无参只读查询（可选 `includeRaw=true/false` 控制是否返回原文，D3 已定稿默认）。**处理**：① 平台检测（Linux + systemd；不满足 → `supported=false` + reason，或 `SEC_` 平台不支持，D3 已定稿统一口径）；② 探测 `sshd` 可执行与版本（参数数组 R-08，超时 5s）；③ 服务单元自动解析（优先 `sshd.service`，`GetUnit` 未命中回退 `ssh.service`）并读运行/自启状态（service-mgmt SysdGateway）；④ 解析 `/etc/ssh/sshd_config` 的 `Include` 指令与已包含文件清单（限定 `/etc/ssh/*` 白名单，单文件大小上限 128 KiB，不跟随符号链接出白名单范围）；⑤ 执行 `sshd -T`（参数数组，超时 10s），解析输出为受管 12 项生效值（键名大小写不敏感；缺失键按 sshd 默认语义补全，默认值表 D3 固化、本 PRD 附录规则 D.1 输入）；⑥ 只读原文：主配置与已包含 drop-in 文件内容（白名单路径、单文件 ≤128 KiB、总量 ≤256 KiB，超限截断并标注 `truncated`）；⑦ 不修改任何文件、不 reload、不写审计。**输出**：`{supported, sshd: {installed, version?, unitName?, activeState?, enabledState?, subState?}, include: {detected, files:[...]}, managedItems: [{key, effectiveValue, source?: file/default}], rawFiles?: [{path, content, truncated}], platformReason?}`（字段 D3 已定稿）。**异常路径**：非 Linux/无 systemd → `supported=false`（不伪造数据）；`sshd` 未安装 → `installed=false` 并提示；`sshd -T` 失败/超时 → 如实返回错误原因（`SEC_` 或字段 unavailable，D3 已定稿），不虚构生效值；配置文件不可读/不存在 → 如实提示；符号链接或不安全路径 → 拒绝读取并记录原因；未授权 → AUTH_008；只读角色调用只读查询正常。 | 两角色只读；不写审计 |
| FR-04 | SSH 安全项结构化编辑（S-103-02，UI） | **输入**：`{changes: {key: value, ...}（受管 12 项任意非空子集）, confirmDanger?: boolean/确认短语（D4 已定稿）, acknowledgeNoKeys?: boolean}`。**处理**：① 前置：平台/安装检测（FR-03）；SSH 配置写互斥锁（并发保存 → 拒绝，`SEC_` 写操作进行中）；② 字段校验（服务端权威，R-14）：未知键 → SEC_001 fields；各键值域校验（见下表 D.1）：`port` 1~65535 整数（单端口）；`permitRootLogin` ∈ `ssh_permit_root_login`；`passwordAuthentication` / `pubkeyAuthentication` / `permitEmptyPasswords` ∈ yes/no；`maxAuthTries` 1~10；`maxSessions` 1~100；`loginGraceTime` 0~600；`clientAliveInterval` 0~3600；`clientAliveCountMax` 0~100；`allowUsers` / `denyUsers` 字符串数组（≤64 项、每项 ≤128 字符、字符白名单 `^[A-Za-z0-9_.@*?-]+$`，空数组=清除受管值）；③ 读取当前生效值（FR-03）；若全部目标键已等于期望值 → 幂等返回 `changed=false`（不写、不重载、不记审计）；④ 防锁死检查：硬拒绝——`passwordAuthentication=no` 且 `pubkeyAuthentication=no`（同时关闭，直接拒绝，`SEC_` 防锁死拒绝）；高风险动作集合 = 变更 `port`、关闭 `passwordAuthentication`、关闭 `pubkeyAuthentication`、`permitRootLogin` 设为 `no` 或 `prohibit-password`、`permitEmptyPasswords` 设为 `yes`、`permitRootLogin` 设为 `yes`（风险提示）：计算风险项——端口变更时检查端口是否被占用（本地监听/连接探测，D3 已定稿口径）、是否等于面板监听端口（panel-core `internal/config` 只读；等于 → 硬拒绝）、firewall 只读 OHS 查询新端口是否放行（未放行 → risk）、SELinux 端口标签只读检查（`getenforce` + `semanage port -l`，enforcing 且无 `ssh_port_t` → risk + 建议命令，不自动修改）、当前 SSH 活跃会话读取（`who`/`ss` 只读，>0 或存在远程连接 → risk 提示，不自动断开）；关闭 `passwordAuthentication` 且未检测到任何可用公钥（遍历 root 与普通登录用户经 FR-05 判定非空且合法，探测失败按「无」从严）→ 强警示项（需 `acknowledgeNoKeys=true`）；存在强确认项而请求未携带有效 `confirmDanger` → 返回 `SEC_` 需强确认错误（data 携带 risks 列表与动作标识，D3 已定稿编号与字段形态；D4 据以展示确认弹层）；⑤ 写回：检测主配置 `Include` 是否覆盖 `/etc/ssh/sshd_config.d/*.conf` 且目录可写 → 目标文件 `/etc/ssh/sshd_config.d/00-dougong.conf`（仅写受管键；读取既有受管文件合并：未修改键保留，空数组清除对应键）；否则回退主配置 `/etc/ssh/sshd_config` 受控块（`# BEGIN dougong managed` / `# END dougong managed`，保留其余行/注释原样）；主配置受控块损坏/重复 → 报错不强行覆盖；⑥ 写回管线：改前备份（复制原文件到 `{面板数据目录}/security-backup/sshd/<yyyyMMdd-HHmmss>/`，目录 0700 / 文件 0600；按目标文件保留最近 20 份，超限裁剪最旧；备份失败 → 不写入，报错）→ 临时文件同目录原子写（权限沿用原文件或 0644，D3 已定稿）→ `sshd -t` 校验（参数数组，超时 10s）：失败 → 恢复备份（原文件不存在则删除新建文件）并尽力再 `sshd -t` → 返回 `SEC_` 配置校验失败已回滚（含 stderr 首行摘要）；⑦ 生效：`SysdGateway.ReloadUnit(unitName)` 优先；`ReloadUnit` 不支持或失败 → `RestartUnit(unitName)`；失败 → 恢复备份 → 重新 reload/restart 原配置（尽力）→ 返回 `SEC_` 重载失败已回滚；⑧ 生效复核：再次 `sshd -T` 核对本次受管键生效值均等于期望值（防其他文件 first-match 抢占）→ 不一致 → 恢复备份 → reload → 返回 `SEC_` 配置未生效已回滚；⑨ 读取服务状态（GetUnit）；写审计 `sshd_config_updated`（detail：变更键、前后值摘要、风险确认标记、回滚结果；不含敏感值）；不自动断开当前会话、不自动修改防火墙或 SELinux。**输出**：`{changed, backupFile?, appliedKeys, effectiveItems?, reloaded, serviceState?, risks?}`（D3 已定稿）。**异常路径**：参数非法（SEC_001 fields）；硬拒绝组合或端口冲突（`SEC_` 防锁死拒绝）；需强确认未确认（`SEC_` 强确认必需）；无公钥关闭密码登录未确认；`sshd` 未安装/平台不支持；备份失败；写文件失败（权限/只读文件系统）→ `SEC_` 写入失败（无变更）；`sshd -t` 失败已回滚；reload/restart 失败已回滚；生效值不一致已回滚；并发写互斥；只读越权（AUTH_008）。 | admin 变更；写审计 `sshd_config_updated` |
| FR-05 | SSH 访问公钥管理（S-103-03，UI） | **输入**：列表 `{user?}`（缺省列出可管理对象及各自公钥数量/摘要）；添加 `{user, publicKey, confirmDanger?}`；删除 `{user, fingerprint, confirmDanger?}`；权限修正 `{user?, fingerprint?}`（缺省修正该用户或全部可管理用户中发现的权限问题）。**处理**：① 对象范围校验：用户为 root（UID 0）或普通登录用户（UID 1000~65533）；系统账号 → `SEC_` 不受支持/受保护；用户不存在 → `SEC_` 用户不存在；home 取自 `/etc/passwd` 且须在允许白名单根（`/root` 与常规家目录，D3 已定稿规则）内，经 EvalSymlinks 校验不得穿越；`.ssh` 或 `authorized_keys` 为符号链接 → 拒绝并报错；② 列表：读取 `<home>/.ssh/authorized_keys`（≤1 MiB；不存在视为空）、逐行解析合法公钥（忽略空行与 `#` 注释；使用 `ssh-keygen -lf` 或等价纯 Go 解析，参数数组）得到类型、SHA256 指纹、注释、行号、权限状态（`.ssh` 700 / `authorized_keys` 600 / 属主）；**不返回公钥 base64 原文、永不接触私钥**；③ 添加：校验单行纯公钥——去除首尾空白后长度 ≤4 KiB、不含换行/控制字符、格式为 `类型 base64 [注释]`、类型 ∈ `ssh_key_type`（拒绝 `ssh-dss`、证书 `ssh-*-cert-v01@openssh.com` 与任何 options 前缀）、base64 合法且可解析、注释 ≤128 字符；同用户同 SHA256 指纹已存在 → 拒绝（`SEC_` 公钥重复）；`.ssh` 不存在则创建（0700，属主 user:主组）；备份（`{面板数据目录}/security-backup/ssh/<时间戳>/`，保留 20 份）→ 追加一行（保留原内容与行序、确保换行结尾）→ 原子写并保持 0600 属主 → 审计 `ssh_key_added`（用户、类型、指纹、注释）；④ 删除：按指纹定位目标行（同指纹多行一并删除并说明）；不存在 → `SEC_` 公钥不存在；备份 → 删除匹配行（保留其余内容/行序/换行）→ 原子写保持权限 → 审计 `ssh_key_deleted`；⑤ 权限修正：对 `.ssh` / `authorized_keys` 存在且非符号链接者 chmod 700 / 600、chown 对应用户:主组；符号链接或异常路径不自动修并报告需人工；审计 `ssh_key_permission_fixed`；⑥ 幂等：权限已合规 → `changed=false` 不写不记审计；添加重复由查重拒绝；删除不存在报错；不做密钥生成、私钥托管/导出、文件导入；写操作强确认（校验/修正按 D4 已定稿确认级别）。**输出**：列表 `[{user, uid, home, keys: [{type, fingerprint, comment, line?}], permission: {sshDir, authorizedKeys, ownerOk, compliant}}]`；操作结果（用户、指纹列表、changed、权限状态）。**异常路径**：用户不存在/受保护；home 不存在或不可读；符号链接/路径越界 → `SEC_`；公钥格式无效/类型不支持/含 options 或证书；重复指纹；文件过大；写失败回滚；并发写互斥；未授权 AUTH_008。 | admin 写（列表两角色只读）；写审计 `ssh_key_added` / `ssh_key_deleted` / `ssh_key_permission_fixed` |

### 4.3 fail2ban 登录防护（S-104）

| 编号 | 需求 | 主流程与规则（输入 / 处理 / 输出 / 异常路径） | 角色 / 审计 |
|------|------|-----------------------------------------------|------------|
| FR-06 | fail2ban 安装与启停（S-104-01，UI） | **输入**：安装 `{}`（或 `{action: install, confirmDanger?}`）；服务操作 `{action: start/stop/restart/enable/disable, confirmDanger?}`。**处理**：① 探测已装：`fail2ban-client` 可执行路径存在 + `fail2ban.service` 单元存在（GetUnit）；② 安装：已安装 → 幂等提示无需安装（不建任务）；未安装 → 检查 env-mgmt 系统包通道可用（不可用 → `SEC_` 系统包通道不可用并返回原因）；强确认（D4 已定稿）→ 向 C-18-01 提交 `fail2ban_install` 任务（`packageNames: ["fail2ban"]`）→ 返回 `{installed:false, taskId, action:"fail2ban_install"}`；不代配第三方软件源（RHEL 系需 EPEL，否则任务失败并附原因）；任务终态由 FR-02 展示；③ 服务操作：未安装 → 拒绝并提示先安装；强确认（D4 已定稿）→ 经 service-mgmt `SysdGateway` 对 `fail2ban.service` 执行 `StartUnit` / `StopUnit` / `RestartUnit` / `EnableUnit` / `DisableUnit` → 读取 `GetUnit` 最新状态返回；成功写审计 `fail2ban_service_changed`（动作、结果、状态）；④ 不自动修改 jail 参数；不自动重启系统。**输出**：`{installed, version?, unitName:"fail2ban.service", activeState?, enabledState?, taskId?}`。**异常路径**：通道不可用 → 拒绝受理；已装重复安装 → 幂等提示；存在在途安全任务 → 拒绝（附 taskId）；SysdGateway 操作失败/等待终态超时 → `SEC_` 服务操作失败（附原因）；未安装执行服务操作 → 拒绝；非 systemd → 不支持；未授权 AUTH_008。 | admin 变更；安装任务审计由 C-18-01 记录（`security_task_created` / `security_task_finished`）；服务操作审计 `fail2ban_service_changed` |
| FR-07 | sshd jail 参数配置（S-104-02，UI） | **输入**：读取（无参）；保存 `{params: {enabled?: bool, maxretry?: int, findtime?: int, bantime?: int, ignoreip?: string[]}, confirmDanger?}`（至少一项；部分更新）。**处理**：① 前置：fail2ban 已安装（未安装 → `SEC_` fail2ban 未安装，引导先安装）；② 读取当前值：优先读取受管落点 `/etc/fail2ban/jail.d/99-dougong-sshd.local` 的 `[sshd]` 段受管键；未在受管文件中出现的键按 fail2ban 配置读取顺序与默认语义回显（读取口径与默认值表 D3 已定稿）；返回 5 参数当前值与来源；③ 校验（R-14）：`enabled` 布尔；`maxretry` 整数 1~20；`findtime` 整数 60~31536000（秒）；`bantime` 整数 60~31536000（秒，不提供 -1 永久封禁）；`ignoreip` 字符串数组 ≤64 项，每项合法 IPv4 / IPv6 / CIDR（拒绝主机名、通配与注入字符）；未知参数 → SEC_001 fields；④ 幂等：合并后值全部无变化 → `changed=false` 不写不重启不记审计；⑤ 写回链：读取既有受管文件（不存在则新建）；备份到 `{面板数据目录}/security-backup/fail2ban/<时间戳>/`（保留 20 份/目标）；临时文件原子写（`[sshd]` 段仅写受管键 = 行，键名固定、值规范化：布尔 true/false、整数、ignoreip 空白分隔；不写其他 jail 与注释外内容）；`fail2ban-client -t` 配置校验（参数数组，超时 10s）→ 失败恢复备份并报错（`SEC_` 配置校验失败已回滚，含 stderr 摘要）→ 重启 `fail2ban.service`（SysdGateway.RestartUnit）→ 失败恢复备份并尽力重启原配置 → 返回 `SEC_` 重启失败已回滚 → 状态确认（`fail2ban-client status sshd` 可读）、返回最新值；写审计 `fail2ban_jail_updated`（变更键前后值、回滚结果）；⑥ 不编辑 `/etc/fail2ban/jail.conf`、`jail.local` 与其他 jail 文件；不做自定义 filter / 自定义 jail；写操作互斥（fail2ban jail 写锁）。**输出**：`{params: {enabled, maxretry, findtime, bantime, ignoreip}, changed?, backupFile?, unitState?}`。**异常路径**：fail2ban 未安装；参数非法；校验失败已回滚；重启失败已回滚；写文件失败（无变更）；并发写互斥；只读越权 AUTH_008；只读用户调用保存接口。 | admin 写 / 两角色可读；写审计 `fail2ban_jail_updated` |
| FR-08 | 封禁列表查看与解封（S-104-03，UI） | **输入**：列表查询 `{}`（返回 sshd jail 封禁 IP + 其他 jail 概览）；解封 `{ip, confirmDanger?}`（固定 sshd jail，不提供其他 jail 参数）。**处理**：① 前置：fail2ban 已安装且服务运行（未安装/未运行 → 如实提示，不返回空列表伪装正常）；② 列表：执行 `fail2ban-client status`（列出全部 jail 名称）与 `fail2ban-client status sshd`（解析 `Banned IP list` 等字段；不同版本输出差异容错，解析失败如实报错）；返回 `{jails: [{name, bannedCount, enabled?}], sshdBannedIps: [...], sshdEnabled}`；其他 jail 仅只读概览，不展示其封禁 IP 列表不可解封（D3 已定稿是否展示其他 jail 计数）；③ 解封：IP 格式严格校验（标准 IPv4 / IPv6 字面量，不允许空格/参数前缀/主机名/注入字符）；重新读取 sshd 封禁列表确认目标 IP 在列（不在 → `SEC_` 封禁记录不存在）；强确认（D4 已定稿）；执行 `fail2ban-client set sshd unbanip <ip>`（参数数组，超时 10s）；失败 → `SEC_` 解封失败；成功 → 审计 `fail2ban_ban_removed`（jail=sshd、ip）→ 返回最新封禁列表；④ 不提供手动加封、不解封其他 jail；只读查询不写审计。**输出**：封禁列表结构 / 解封结果 + 最新列表。**异常路径**：fail2ban 未安装/未运行；命令执行失败/超时；输出解析失败；IP 非法；IP 未封禁；未授权 AUTH_008。 | admin 解封 / 两角色可读；写审计 `fail2ban_ban_removed` |
| FR-09 | 运行状态与日志查看（S-104-04，UI） | **输入**：状态查询（无参）；日志查询 `{lines?: int（默认 200，上限 200），source?: auto/file/journal（D3 已定稿）}`。**处理**：① 安装态：`fail2ban-client` 可执行与版本（`--version`，参数数组）；② 运行态：`SysdGateway.GetUnit("fail2ban.service")`（activeState / subState / enabledState）；③ jail 列表：`fail2ban-client status` 解析 jail 名列表与各 jail 计数（`fail2ban-client status <jail>` 逐个读取计数，失败则计数置空并标注，D3 已定稿批量口径/上限如 ≤20 个 jail）；④ 日志尾部：来源 `file` 优先读取 `/var/log/fail2ban.log`（白名单路径，校验常规文件非符号链接，读文件尾部 ≤2 MiB 后按行切取最后 `lines` 行，单行长度上限如 4 KiB 截断）；文件不存在/不可读 → 回退 `JournalGateway.Read(ctx, "fail2ban.service", ..., limit: lines)`；仍不可读 → 返回 `log.unavailable=true` + reason；响应注明 `source: file/journal` 与读取时间；⑤ 只读，不修改任何配置、不写审计；不返回敏感凭据（fail2ban 日志天然无密码）。**输出**：`{installed, version?, unit?: {activeState, enabledState, subState}, jails: [{name, enabled?, total?, banned?}], log: {source, lines: [...], unavailable?, reason?}}`。**异常路径**：未安装 → `installed=false`（其余字段空/不可用）；未运行 → unit 状态如实 + jails 空并提示；命令失败；日志不可读 → unavailable + reason；参数非法（lines 超限 → SEC_001 或夹取，D3 已定稿）；未授权 AUTH_008。 | 两角色只读；不写审计 |

### 4.4 Linux 系统用户管理（S-105）

| 编号 | 需求 | 主流程与规则（输入 / 处理 / 输出 / 异常路径） | 角色 / 审计 |
|------|------|-----------------------------------------------|------------|
| FR-10 | 系统用户列表与详情查看（S-105-01，UI） | **输入**：列表 `{keyword?, filter?: all/regular/system/locked, page?, pageSize?}`；详情 `{user?（用户名或 uid）}`。**处理**：① 读取 `/etc/passwd` 与 `/etc/group`、`/etc/shadow`（仅派生布尔，不返回任何哈希/密文字段）、`/etc/shells`；读取失败（passwd）→ `SEC_` 读取失败；shadow 不可读 → 锁定/空口令字段置 `null` 并标注 `shadowUnavailable=true`；② 组装用户条目：`username`、`uid`、`gid`、`comment`（gecos 可选）、`home`、`shell`、`isRegular`（`uid>=1000 && uid<65534`）、`isProtected`（root 或系统账号）、`locked`（shadow 口令字段以 `!` 或 `*` 开头）、`passwordSet`（以 `$` 开头）、`emptyPassword`（字段为空），仅派生布尔；③ 详情附加：`groups`（主组 + `/etc/group` 中附加组）、`sudoSources`（来自 FR-14 的 sudoers 只读解析按用户/组主体匹配的摘要：文件名、命令范围、NOPASSWD、managed 标记；解析失败标注 unavailable）、`sshKeys`（复用 FR-05 只读：公钥数量 + 指纹/类型/注释摘要；不可用标注 unavailable）、`sessions`（当前登录会话，`who` 解析或 utmp，尽力而为）与 `lastLogin`（`lastlog` 尽力而为；命令缺失/解析失败置 `null`，不阻断）；④ 支持关键字搜索（用户名/UID/注释，D3 已定稿）与筛选；排序（UID 升序 D3 已定稿）；分页或全量（用户量小，D3 已定稿，默认 ≤ 500 条提示截断）；⑤ 只读，不写审计。**输出**：列表 `{items, total}` 与详情 DTO（字段命名 D3 已定稿；绝不含 `/etc/shadow` 哈希）。**异常路径**：passwd 不可读 → 错误；shadow 不可读 → 派生字段 null + 标注；sudoers/公钥/登录信息读取失败 → 对应字段 null + 标注不阻断；用户不存在 → `SEC_` 用户不存在；非法筛选值 SEC_001；未授权 AUTH_008。 | 两角色只读（脱敏）；不写审计 |
| FR-11 | 系统用户创建与删除（S-105-02，UI） | **输入**：创建 `{username, createHome: bool（默认 true）, shell, primaryGroup?, groups?: string[], confirmDanger?}`；删除 `{username, removeHome: bool（默认 false）, confirmDanger?, confirmRemoveHome?（删除家目录时额外确认，D4 已定稿形态）}`。**处理**：① 创建校验：`username` 匹配 `^[a-z_][a-z0-9_-]{0,31}$`（否则 SEC_001 fields）；已存在同名用户 → `SEC_` 用户已存在；同名用户组已存在时若为系统组或不合规 → 如实报错（D3 已定稿规则）；`shell` 必须 ∈ `/etc/shells`（读取失败 → 拒绝并提示）；`primaryGroup` 若指定：必须存在且 GID ≥ 1000（系统组 → `SEC_` 组受保护/不可用），缺省使用 `useradd -U` 创建同名用户组（策略与命令参数 D3 已定稿）；`groups` 每个必须存在且 GID ≥ 1000、去重、数量上限（D3 已定稿，建议 ≤16）；强确认（D4 已定稿）；执行 `useradd`（参数数组：`-m`/`-M`、`-s <shell>`、`-g` / `-U`、`-G <groups>`；精确 flags 与 `LC_ALL=C` 环境注入由 D3 已定稿）；非零退出 → `SEC_` 用户创建失败（附 stderr 首行摘要）；成功后读取新用户（FR-10）返回并写审计 `system_user_created`（username、uid、shell、groups；不含密码）；若 useradd 后附加设置失败，如实报告并说明残留（是否自动 `userdel` 清理 D3 已定稿）。② 删除校验：用户存在（不存在 → `SEC_` 用户不存在）；仅普通用户（root / 系统账号 → `SEC_` 用户受保护）；强确认（D4 已定稿）；读取活动登录会话，若存在 → 风险提示并需确认（D3 已定稿是否硬拒）；`removeHome=false`：执行 `userdel <username>`；`removeHome=true`：须 `confirmRemoveHome` 额外确认（否则 `SEC_` 需强确认）→ 执行 `userdel -r <username>`；非零退出 → `SEC_` 用户删除失败（若用户已删但家目录残留，如实报告失败阶段，D3 已定稿错误码）；成功 → 写审计 `system_user_deleted`（username、uid、removeHome）；不自动删除其 sudo 授权项或公钥文件（家目录保留时自然留存；提示管理员另行清理，D3 可评估）。**输出**：创建 → 新用户详情；删除 → `{deleted: true, homeRemoved}`。**异常路径**：用户名非法/已存在；shell 非法；组不存在/受保护；删除受保护账号；存在活动会话；`useradd`/`userdel` 非零退出；家目录删除失败；并发写互斥（用户管理写锁，D3 已定稿范围）；未授权 AUTH_008。 | admin 变更；写审计 `system_user_created` / `system_user_deleted` |
| FR-12 | 用户锁定解锁与密码重置（S-105-03，UI） | **输入**：锁定/解锁 `{action: lock/unlock, username, confirmDanger?}`；重置密码 `{action: reset_password, username, newPassword, confirmDanger?}`（服务端只收一次密码；两次一致校验由前端与服务端附加确认字段做，D3 已定稿）。**处理**：① 对象校验：用户存在（不存在 → `SEC_` 用户不存在）；仅普通用户（UID 1000~65533；root/系统账号 → `SEC_` 用户受保护）；② 锁定：读取当前锁定状态（FR-10）；已锁定 → 幂等返回 `changed=false`；否则强确认 → `usermod -L <username>`（参数数组，超时 10s）；失败 → `SEC_` 用户锁定失败；成功 → 读回状态，写审计 `system_user_locked`；③ 解锁：未锁定 → 幂等 `changed=false`；否则强确认 → `usermod -U <username>`；失败 → `SEC_` 用户解锁失败；成功 → 写审计 `system_user_unlocked`（若解锁后因无密码仍无法登录，按系统行为如实呈现，不虚构可登录）；④ 重置密码：密码规则——长度 8~128（字符数按 UTF-8 码点或以字节计 D3 已定稿）、不含 `\n`/`\r`/NUL、非全空白；不满足 → SEC_001 fields（不返回密码内容）；强确认（D4 已定稿）；执行 `chpasswd`（`exec.CommandContext`，参数数组无密码；`Stdin = strings.NewReader(username + ":" + password + "\n")`；不注入密码到 argv/env；超时 10s）；stdout/stderr 不直接回显（仅捕获用于失败摘要，并对摘要做防密码回显脱敏：若输出意外包含密码则替换为 `***`，D3 已定稿）；非零退出 → `SEC_` 密码重置失败（不含密码）；成功 → 写审计 `system_user_password_reset`（仅 username、结果；**绝不含密码**）；响应不回显密码；密码仅内存态短暂存在，不落日志/库/前端存储；不强制断开该用户已有登录会话（提示）；⑤ 全部写操作互斥（同对象写锁，D3 已定稿）。**输出**：`{username, action, changed, locked?, passwordReset?: bool}`。**异常路径**：用户不存在/受保护；密码不合规（SEC_001 fields，不泄露密码）；命令失败/超时；既有状态已满足 → 幂等；并发写互斥；未授权 AUTH_008。 | admin 变更；写审计 `system_user_locked` / `system_user_unlocked` / `system_user_password_reset`（不含密码） |

### 4.5 用户组与 sudo 授权管理（S-106）

| 编号 | 需求 | 主流程与规则（输入 / 处理 / 输出 / 异常路径） | 角色 / 审计 |
|------|------|-----------------------------------------------|------------|
| FR-13 | 用户组查看与维护（S-106-01，UI） | **输入**：列表查询 `{keyword?}`；创建 `{groupName, confirmDanger?}`；删除 `{groupName, confirmDanger?}`；成员操作 `{action: add_member/remove_member, groupName, username, confirmDanger?}`。**处理**：① 列表：读取 `/etc/group`（+ `/etc/passwd` 主组映射）：`name`、`gid`、`members[]`、`isSystem`（`gid<1000`）、`isPrimaryGroupOf[]`（以该组为主组的用户）；支持关键字筛选；只读不写审计；② 创建：组名匹配 `^[a-z_][a-z0-9_-]{0,31}$` 且不与现有组/用户冲突（冲突 → `SEC_` 组已存在或校验失败）；`groupadd <groupName>`（参数数组，超时 10s）；成功后校验新组 GID ≥ 1000（不满足则如实报错与处理 D3 已定稿，避免系统组误建）；写审计 `system_group_created`（name、gid）；③ 删除：组存在（不存在 → `SEC_` 组不存在）；GID ≥ 1000（系统组 → `SEC_` 组受保护）；无成员且非任何用户的主组（否则 `SEC_` 组非空 / 主组保护，返回原因）；强确认；`groupdel <groupName>`；失败 → `SEC_` 组删除失败；成功 → 审计 `system_group_deleted`；④ 成员操作：组须存在且非系统组（系统组 → 拒绝）；用户须存在且为普通登录用户（root/系统账号 → `SEC_` 用户受保护）；添加：已是成员 → 幂等 `changed=false`；否则强确认 → `gpasswd -a <username> <groupName>`（参数数组）→ 审计 `system_group_member_added`；移除：非成员 → 幂等；否则强确认 → `gpasswd -d <username> <groupName>`（若该组是用户主组则无法移除，需先改主组——`gpasswd -d` 语义失败，如实报错）→ 审计 `system_group_member_removed`；⑤ 写操作互斥（组/用户写锁范围 D3 已定稿）。**输出**：组列表 / 组信息与操作结果。**异常路径**：非法组名；已存在；受保护系统组；组非空/主组；用户不存在/受保护；命令失败；并发写互斥；未授权 AUTH_008。 | admin 写 / 两角色可读；写审计 `system_group_created` / `system_group_deleted` / `system_group_member_added` / `system_group_member_removed` |
| FR-14 | sudoers.d 授权项管理（S-106-02，UI） | **输入**：列表查询 `{}`；创建/更新 `{fileName?（更新时定位；创建可省略）, principalType: user/group, principal, commands: "ALL" 或 string[], nopasswd: bool, confirmDanger?}`；删除 `{fileName, confirmDanger?}`。**处理**：① 列表：读取 `/etc/sudoers.d/`（白名单目录；不跟随符号链接；跳过 `.` 开头与 `~` 结尾文件（sudo 忽略规则），D3 已定稿展示口径）；单文件 ≤64 KiB；逐文件给出 `fileName`、`managed`（首行精确为 `# dougong: managed sudoers`）、`size`、`mode/owner`、授权摘要（解析行：`principal [: hostList] = [(runas)] [NOPASSWD:] Cmnd_Spec_List` 的简化摘要：主体、是否 NOPASSWD、命令列表；解析失败标 `summaryUnavailable=true` 但不阻断列表）；`/etc/sudoers.d` 不存在 → 返回空列表 + `dirAvailable=false`（写操作拒绝并提示）；② 写操作对象限定：仅面板管理文件，命名 `dougong-user-<name>`（principalType=user，name 匹配 `^[a-z][a-z0-9_-]{0,31}$`）或 `dougong-group-<name>`（principalType=group）；请求指定其他文件名（含外部文件、含 `..`/`/`/非法字符）→ 拒绝（`SEC_` 授权文件不可修改 / 校验失败）；③ 授权项校验（R-14）：主体必须存在（用户：任意已存在用户，含 root? 允许已存在用户；组：任意已存在组，含 sudo/wheel 等系统组——组管理仍只写非系统组，sudo 授权主体可引用任意已存在组）；`commands`: `"ALL"` 或非空数组 1~16 条，每条以 `/` 开头、匹配 `^[A-Za-z0-9_./+@:=-]+$`（不含空白、逗号、冒号、`#`、换行等，不允许参数，D3 已定稿精确字符白名单与错误字段）；`nopasswd` 布尔；未知字段拒绝；④ 渲染：`# dougong: managed sudoers\n<principal> ALL=(ALL) [NOPASSWD: ]<commands（ALL 或逗号+空格连接）>\n`（group principal 前缀 `%`；固定 `ALL=(ALL)` runas；模板细节 D3 已定稿，但须保证 visudo 可解析）；⑤ 写回链：读旧文件（更新时；须 managed=true，否则拒绝——外部文件不可改）→ 备份旧文件（若存在）到 `{面板数据目录}/security-backup/sudoers/<时间戳>/`（保留 20 份/目标）→ 写临时文件（同目录，0600，`<fileName>.dougong.tmp`，D3 已定稿名）→ `visudo -cf <临时文件>` 单文件语法校验（参数数组，超时 10s）：失败 → 删除临时文件并返回 `SEC_` sudo 授权校验失败（附 stderr 摘要）+ 不触碰正式文件；通过 → 原子 rename 到位 → `visudo -c` 全量校验（校验 `/etc/sudoers` 含全部 include，超时 10s）：失败 → 恢复备份（或删除新文件）→ 尽力再 `visudo -c` → 返回 `SEC_` sudo 配置校验失败已回滚；成功 → 写审计 `sudo_grant_created` / `sudo_grant_updated`（fileName、principal、commands 摘要、nopasswd；回滚结果）；⑥ 删除：仅 managed 文件；备份 → 删除文件 → `visudo -c` 全量校验 → 失败恢复备份并返回 `SEC_` 已回滚；成功 → 审计 `sudo_grant_deleted`；⑦ 不编辑 `/etc/sudoers` 主文件；写操作互斥（sudoers 写锁）。**输出**：文件清单/操作结果（fileName、managed、摘要）。**异常路径**：sudoers.d 不存在；文件名/主体/命令/字段非法（SEC_001 fields / `SEC_` 校验失败）；外部文件不可改；`visudo -cf` 失败；全量校验失败已回滚；写失败；并发写互斥；未授权 AUTH_008。 | admin 写 / 两角色可读；写审计 `sudo_grant_created` / `sudo_grant_updated` / `sudo_grant_deleted` |

### 4.6 安全基线巡检（S-107）

| 编号 | 需求 | 主流程与规则（输入 / 处理 / 输出 / 异常路径） | 角色 / 审计 |
|------|------|-----------------------------------------------|------------|
| FR-15 | 安全基线巡检扫描（S-107-01，UI） | **输入**：无参（每次调用即重新实时扫描；可带 `includeEvidence?` D3 已定稿）。**处理**：① 平台检测（不支持 → `SEC_` 平台不支持，不伪造通过）；② 按 12 项清单（附录规则 D.2）逐项执行只读检查（单依赖调用设超时如 5s；整体扫描超时上限如 30s，超时项置 `unknown`；各项独立，单项异常不阻断其他项）：`empty_password`（读 shadow 派生存在可登录账号空口令）、`uid_zero_extra`（passwd 中 UID 0 且非 root）、`root_ssh_login`（FR-03 `sshd -T` PermitRootLogin）、`password_auth_enabled`（PasswordAuthentication）、`permit_empty_passwords`（PermitEmptyPasswords）、`max_auth_tries`（MaxAuthTries）、`ssh_port`（Port）、`open_ports_firewall`（firewall 只读 OHS 监听端口与放行对照）、`security_updates`（FR-17 安全更新列表数量，不联网刷新索引——只读本机索引结论）、`selinux_apparmor`（`getenforce`/AppArmor 状态尽力而为）、`fail2ban_status`（FR-09 安装/运行/sshd jail 启用状态）、`authorized_keys_permission`（FR-05 对可管理用户的权限/属主/符号链接检查）；③ 每项产出 `{id, name, status（pass/info/risk/unknown）, evidence（结构化/文本事实，不含敏感值）, suggestion, fixable, fixAction?, detailReason?}`（字段 D3 已定稿），并汇总 `{risk, info, pass, unknown}` 数量与 `scannedAt`（UTC ISO-8601）；④ 实时只读、不修改系统、不落库、不缓存、不定时、无历史；重复调用幂等（结果随实况变化）；不写审计。**输出**：`{supported, items[], summary, scannedAt}`。**异常路径**：平台不支持 → 明确错误/不支持（不返回全 pass）；单项依赖不可用（sshd 未安装、fail2ban 未安装、firewall 无后端、不能读 shadow、`semanage` 不存在）→ 对应项 `unknown` 或按清单映射（如 fail2ban 未安装 → `risk` 附指引），不阻断其他项；整体超时 → 未完成项 `unknown` + 原因；未授权 AUTH_008。 | 两角色只读；不写审计 |
| FR-16 | 巡检项一键修复（S-107-02，UI） | **输入**：`{items: [checkId, ...], confirmDanger?: boolean/确认短语（D4 已定稿）}`（空数组/含未知项 → SEC_001 fields）。**处理**：① 先执行一次实时巡检（FR-15）作为基准（避免基于过期结果）；② 请求项校验：每一项必须 ∈ 可修复集合且当前 `fixable=true` 且状态为 `risk` / `info` / 可修复的 `pass`（`pass` 且 fixable → 跳过 `alreadyOk`；不可修复项 → 拒绝请求并列出不可修复项（SEC_001 / `SEC_` 校验失败，D3 已定稿）；未确认高风险修复 → 强确认校验（`confirmDanger` 缺失 → `SEC_` 强确认必需，返回将修复项列表与影响））；③ 逐项执行（顺序，项间独立；共用对应写回管线锁）：`root_ssh_login` → 调 FR-04 写 `permitRootLogin=prohibit-password`（走备份→`sshd -t`→回滚→reload→复核）；`password_auth_enabled` → 写 `passwordAuthentication=no`（若当前无可用公钥，按 FR-04 强警示口径：一键修复是否需 `acknowledgeNoKeys`——是，一并校验，D3 已定稿字段）；`permit_empty_passwords` → 写 `permitEmptyPasswords=no`；`fail2ban_status` → 若未安装：该项不可修复（返回 failed/skipped 并提示先安装）；已安装：调 FR-07 启用 sshd jail（`enabled=true`，保留其他参数）；`GetUnit` 显示服务未运行 → `SysdGateway.StartUnit("fail2ban.service")`；`authorized_keys_permission` → 调 FR-05 修正发现的权限/属主问题（符号链接项跳过并标 `manual`）；每项结果 `{id, result: succeeded/failed/skipped/manual, message, rolledBack?}`；单项失败不阻断其他项；④ 全部完成后自动重新执行 FR-15 返回最新巡检结果；⑤ 写审计 `security_check_fixed`（detail：修复项逐项结果、回滚结论；不含敏感值）；⑥ 幂等：修复后状态已满足 → skipped/alreadyOk；不提供「全部修复」自动选择（必须显式提交 items）。**输出**：`{results: [...], scan: {…最新巡检结果…}}`。**异常路径**：请求含不可修复项/未知项（SEC_001）；需强确认未确认；无公钥关闭密码登录需额外确认；某项写回校验失败已回滚（该项 failed + 回滚说明，继续其他项）；fail2ban 未安装；并发写互斥；平台不支持；未授权 AUTH_008。 | admin 变更；写审计 `security_check_fixed` |

### 4.7 系统安全更新（S-108）

| 编号 | 需求 | 主流程与规则（输入 / 处理 / 输出 / 异常路径） | 角色 / 审计 |
|------|------|-----------------------------------------------|------------|
| FR-17 | 安全更新检查与列表（S-108-01，UI） | **输入**：检查列表 `{}`；刷新索引 `{action: refresh_index, confirmDanger?}`（admin）。**处理**：① 通道探测：经 env-mgmt 系统包通道 `DetectSystemChannel` 获取包管理器（apt / dnf；yum 回退按通道探测结论，D3 已定稿；不可用/不支持 → `SEC_` 系统包通道不可用，data 带 reason，不返回空列表伪装正常）；② 检查列表：调用通道 `ListUpgradable`（只读本机软件源索引、不联网、不刷新索引）；按安全更新口径判定（附录规则 D.4）：apt 候选版本来源套件名以 `-security` 结尾或 Origin 为 `Debian-Security` / `Ubuntu` 安全源；dnf 使用 `check-update --security` 结果（由通道返回 security 标记或原始字段由本域判定，D3 已定稿）；输出 `securityUpdates: [{name, currentVersion, candidateVersion, source, summary?}]` 与 `otherUpgradableCount`（非安全可升级数量）、`manager`、`checkedAt`；不缓存（每次实时读本机索引，D3 可评估短 TTL）；不写审计；③ 刷新索引（管理员显式）：强确认（D4 已定稿）→ 调通道 `RefreshIndex`（apt-get update / dnf makecache；用户主动联网，R-09 例外语义）→ 成功后重新执行检查列表并返回；失败 → `SEC_` 软件源索引刷新失败（附原因；原列表检查仍可单独调用）；可选审计 `security_update_index_refreshed`（D3 已定稿）；④ 不自动/不定时刷新索引；不安装。**输出**：`{supported, manager, securityUpdates[], otherUpgradableCount, checkedAt}`。**异常路径**：通道不可用/不支持；索引读取失败/命令超时；刷新索引失败（网络/源配置错误，如实返回，不影响只读列表接口）；解析异常行跳过并计数（D3 已定稿）；非法请求字段 SEC_001；只读用户调用刷新索引 → AUTH_008；未授权 AUTH_008。 | 列表两角色只读；刷新索引 admin（可选审计 `security_update_index_refreshed`，D3 已定稿） |
| FR-18 | 安全更新安装（S-108-02，UI） | **输入**：`{packageNames?: string[], all?: bool, confirmDanger?: boolean/确认短语（D4 已定稿）}`（`packageNames` 与 `all：true` 二选一，均空 → SEC_001）。**处理**：① 重新调用 FR-17 当前安全更新列表（服务端权威基准）；`all=true` → 取全部安全更新包名；若安全更新列表为空 → `SEC_` 无可安装安全更新；② 包名校验：去重、数量上限（D3 已定稿，建议 ≤200）、每个包名匹配包名白名单 `^[a-z0-9][a-z0-9+.-]{0,127}$` 且属于当前安全更新清单（不在 → `SEC_` 校验失败 fields 或 `SEC_001`，D3 已定稿）；③ 强确认：缺失有效 `confirmDanger`/确认短语 → `SEC_` 强确认必需（data 返回将安装包名、版本、风险提示标识：不可自动回滚 / 可能影响运行中服务 / 不自动重启）；强确认弹层文案由 D4 已定稿；④ 互斥与受理：调用 C-18-01 受理 `security_update_install` 任务（存在在途安全任务 → `SEC_` 任务互斥并附在途 taskId，不建任务）；成功返回 `{taskId, action:"security_update_install", status:"pending", packageNames}`；⑤ 后台执行由 C-18-01 完成（env-mgmt 系统包通道安装/升级；apt 非交互 + `--force-confdef --force-confold`；dnf `-y`）；不自动重启系统或服务；任务终态后由前端刷新任务详情（FR-02）与 FR-17 剩余安全更新列表；`rebootRequired` 在任务结果中如实呈现（`/var/run/reboot-required` 存在或 `dnf needs-restarting -r` 退出码 1，尽力而为）；⑥ 审计由 C-18-01 记录（`security_task_created` / `security_task_finished`）；不提供任务取消与自动重试。**输出**：`{taskId, action, status, packageNames}`。**异常路径**：无安全更新；`packageNames` 非法/不在清单；确认缺失；在途任务互斥；系统包通道不可用；任务执行失败（C-18-01 记录 failed + error + output_tail）；平台不支持；未授权 AUTH_008。 | admin 变更；审计由 C-18-01 统一（`security_task_created` / `security_task_finished`） |

### 4.8 跨模块协作清单

| 编号 | 提供方模块 | 约定契约 | 消费场景（FR） | 状态 |
|------|-----------|----------|---------------|------|
| B.1 | account-auth | 权限键 `security.view` / `security.manage` 入权限目录（40→42；view 16→17 / manage 15→16 / sensitive 9 不变；内置 readonly 16→17；非保留；`security.manage` 蕴含 `security.view`）；审计动作码与 object_type 入审计字典（23 码，server-security-api.md §3.4） | 全部接口守卫、菜单权限过滤、审计留痕（FR-01~FR-18） | **已同步**（2026-12-26）：api-account-auth.md v2.14 增量 v2.14（权限目录 40→42、审计字典 259→282）；代码阶段：`internal/service/auth/permissions.go` 与角色计数测试、前端 `AUDIT_ACTION_TEXT` |
| B.2 | panel-core | 菜单项 `security`（Permission `security.view` / Title 服务器安全 / Path `/security` / Icon `shield` / Order 710 / Visibility [admin, readonly]）、前端路由 `/security`、面板监听端口只读 | 菜单与路由挂载；FR-04 端口冲突校验 | **已同步**（2026-12-26）：api-panel-core.md v3.10 增量 v3.10（菜单登记）；代码阶段：`cmd/dougong/main.go` MenuRegistry、前端路由与 `MENU_ICONS`（`shield` 已有映射） |
| B.3 | firewall | 只读 OHS `FirewallAllowanceGateway`：按端口/协议查询当前后端放行状态（含匹配规则摘要）+ 监听端口与防火墙放行对照（复用 S-43-02 口径；`PortAllowStatus` / `ListenPortComparison`） | FR-04 改端口前防锁死检查；FR-15 `open_ports_firewall` 巡检项 | **已同步**（2026-12-26）：api-firewall.md v1.4 增量 v1.4（只读 OHS 提供方登记）；不新增/修改规则写入 |
| B.4 | service-mgmt | `SysdGateway` 复用（GetUnit / StartUnit / StopUnit / RestartUnit / EnableUnit / DisableUnit）+ **新增 `ReloadUnit(ctx, name)`**；`JournalGateway.Read` 复用 | FR-03 / FR-04 sshd 状态与 reload/重启；FR-06 / FR-07 fail2ban 状态与启停；FR-09 日志回退 | **已同步**（2026-12-26）：api-service-mgmt.md v1.3 增量 v1.3（SysdGateway + `ReloadUnit`、JournalGateway 复用）；代码阶段：`internal/adapter/sysd` 实现 `ReloadUnit` |
| B.5 | env-mgmt | 进程内 OHS `SystemPackageGateway`：`DetectSystemChannel` / `RefreshIndex` / `ListUpgradable`（含来源字段）/ `InstallSystemPackages`（参数数组、非交互、输出尾部）/ `QueryInstalled` | FR-06 fail2ban 安装；FR-17 检查与刷新索引；FR-18 安全更新安装（经 C-18-01 后台执行）；FR-01 执行 | **已同步**（2026-12-26）：api-env-mgmt.md v1.15 增量 v1.15（系统包通道 OHS 提供方登记）；代码阶段：`internal/service/envmgmt` 导出、`internal/adapter/envpack` 扩展 |
| 备注 | help（后续） | 后续帮助文档增补服务器安全功能手册与 `SEC_` 错误码释义 | —（本轮不修改 help 产物） | 备注项（不阻塞） |

## 第五部分：业务规则汇总

| 编号 | 规则 | 来源 |
|------|------|------|
| R-03 | 全部变更类操作写审计：SSH 安全项保存、公钥添加/删除/权限修正、fail2ban 服务操作、sshd jail 参数保存、解封、系统用户创建/删除/锁定/解锁/密码重置、用户组创建/删除/成员增删、sudo 授权项创建/更新/删除、巡检项一键修复、安全任务受理与终态（含安全更新安装与 fail2ban 安装）、刷新软件源索引（必写审计 `security_update_index_refreshed`）；来源=web；结果 success/failure；detail 脱敏（不含口令/密码/公钥原文/私钥）；查看类与只读扫描不写审计；越界拒绝不记审计 | idea.md §4.1 M1 / D0 安全底线 / kb |
| R-08 | 外部命令一律字面量参数数组：`sshd -t` / `sshd -T` / `sshd -V`、`useradd` / `userdel` / `usermod -L/-U`、`chpasswd`（密码经 stdin 不进 argv）、`groupadd` / `groupdel` / `gpasswd`、`visudo -cf` / `visudo -c`、`fail2ban-client`（`-t` / `status` / `set sshd unbanip` / `--version`）、`ssh-keygen -lf`（或等价纯 Go 解析）、`who` / `ss` / `lastlog`、`getenforce` / `semanage`、`dnf needs-restarting` 等均不拼 shell 字符串、不注入用户输入 | idea.md §7 / D0 安全底线 / ⚠️A16 |
| R-09 | 零遥测、零外部网络：本模块运行期除管理员显式「刷新软件源索引」（env-mgmt 通道 apt-get update / dnf makecache，用户主动联网）外不发起外部请求；SSH/fail2ban/系统用户/sudoers/巡检/任务执行均本地操作；不访问真实服务器信息以免泄密；无 phone-home、无统计 | idea.md §3 / D0 安全底线 / ⚠️A11 / ⚠️A16 |
| R-14 | 服务端校验不信任前端：全部请求字段（端口、枚举、数值范围、用户名/组名/组名/shell/命令/公钥/IP/包名/文件名校验）在服务端重新校验；非法值返回字段级校验错误并定位字段 | idea.md §7 / D0 安全底线 |
| ADR-018 | 只读边界：readonly 可查看全部只读视图（SSH 配置与原文、公钥指纹、fail2ban 状态/日志/封禁/参数、系统用户/组/sudo 授权摘要（脱敏）、巡检结果、安全更新列表、任务列表与详情）；全部写接口 `RequirePerm(security.manage)` + CSRF，只读越界拒绝（AUTH_008）；只读页面不渲染写入口 | D0 / kb / ⚠️A12 |
| ADR-026 | 密码复杂度从宽：系统用户密码最小长度 8（本模块取 8~128 字符范围，不强制字符类）；密码不回显、不落日志、不落审计、不落库、不写前端持久化 | D0 Q4 / kb / ⚠️A8 |
| ADR-044 | 细粒度权限：新增 `security.view` / `security.manage` 入 40→42 键权限目录；读接口 `security.view`、写接口 `security.manage`；菜单按有效权限过滤；`security.manage` 蕴含 `security.view`；非保留权限自定义角色可选 | D1 AA 附录B.1 / kb |
| I-02 | 敏感数据零回显零落库：`/etc/shadow` 口令哈希永不返回（仅派生布尔）；永不接触/返回私钥；`authorized_keys` 不返回公钥原文（仅类型/SHA256 指纹/注释）；密码经 stdin 传递、不回显、不落日志/审计/库；任务输出尾部限长脱敏；审计 detail 不含敏感值 | D0 安全底线 / ⚠️A5 / ⚠️A8 / ⚠️A12 |
| ⚠️A1 | 模块定位与平台范围：`server-security`；四类范围全选；仅同机 Linux + systemd（Debian 11+ / Ubuntu 20.04+ / RHEL 9 系）；非 Linux/无 systemd 不支持（能力位/`SEC_` 错误，不伪造数据） | D0 Q1 / Q2 / D1 AA |
| ⚠️A2 | SSH 受管安全项清单：12 项（Port、PermitRootLogin、PasswordAuthentication、PubkeyAuthentication、PermitEmptyPasswords、MaxAuthTries、MaxSessions、LoginGraceTime、ClientAliveInterval、ClientAliveCountMax、AllowUsers、DenyUsers）；其余 sshd 指令只读不托管 | D1 AA 附录D.1 |
| ⚠️A3 | SSH 写入与生效策略：优先 drop-in `/etc/ssh/sshd_config.d/00-dougong.conf`（检测 Include 覆盖与排序、`sshd -T` 复核生效值）；无 Include 回退主配置受控块（`# BEGIN/END dougong managed`）；备份 `{面板数据目录}/security-backup/sshd/<时间戳>/` 每文件保留最近 20 份；备份→临时原子写→`sshd -t`→失败回滚→reload 优先（`ReloadUnit`）/失败回退 restart→`sshd -T` 生效复核；reload/重启失败与生效值不一致均自动回滚 | D0 Q3 / D1 AA 附录D.1 |
| ⚠️A4 | 防锁死口径：端口 1~65535、未被占用、不得等于面板端口；改端口前只读检查防火墙放行（firewall OHS）与 SELinux 端口标签（提示命令，不自动改）；不自动增删防火墙规则/不自动改 SELinux 标签；改端口 / 关闭密码登录 / 关闭公钥登录 / 关闭 root 登录 / 允许空口令 / 设 PermitRootLogin=yes → 强确认 + 当前 SSH 活跃会话风险提示；硬拒绝密码登录与公钥登录同时关闭；关闭密码登录无可用公钥 → 强警示 + 显式确认；不自动断开当前会话 | D0 Q3 / D1 AA 附录D.1 |
| ⚠️A5 | SSH 访问公钥管理：范围 root（UID 0）+ 普通登录用户（UID 1000~65533）；路径 `<home>/.ssh/authorized_keys`（home 取自 passwd，白名单根 + EvalSymlinks 防穿越，拒绝符号链接）；仅展示类型 / SHA256 指纹 / 注释；粘贴添加单行纯公钥（类型白名单 `ssh_key_type`；拒绝 ssh-dss、证书与 options；同指纹查重）；按指纹删除；权限校验与修正（`.ssh` 700 / `authorized_keys` 600 / 属主）；写入前备份（保留 20 份）；不做密钥生成、私钥托管/导出、导入文件 | D0 Q3 / D1 AA 附录D.2 |
| ⚠️A6 | fail2ban 配置与范围：仅 sshd jail 5 参数（`enabled` / `maxretry` 1~20 / `findtime` 60~31536000 秒 / `bantime` 60~31536000 秒 / `ignoreip` IP/CIDR ≤64 项）；落点 `/etc/fail2ban/jail.d/99-dougong-sshd.local`（`[sshd]` 段）；备份（保留 20 份）→ 原子写 → `fail2ban-client -t` 校验 → 失败回滚 → 重启 `fail2ban.service`；不做自定义 filter/jail，不编辑其他 jail；其他 jail 只读展示状态与计数；解封仅 sshd jail；不提供手动加封 | D0 Q5 / D1 AA 附录D.3 |
| ⚠️A7 | fail2ban 安装与日志：已装判定=可执行文件 + 服务单元；未装经 env-mgmt 系统包通道安装（异步任务 `fail2ban_install`）；不代配第三方源（RHEL 需 EPEL，否则失败并附原因）；启停/重启/自启经 SysdGateway（`fail2ban.service`）；安装后不自动改写 jail 参数；日志尾部优先 `/var/log/fail2ban.log`（白名单，≤200 行），不可读时经 JournalGateway 按 `fail2ban.service` 读取 | D0 Q5 / D1 AA 附录D.3 |
| ⚠️A8 | Linux 系统用户管理范围与保护：写操作仅普通登录用户（UID 1000~65533）；root（UID 0）与系统账号（UID 1~999、65534）受保护（不可删除/锁定/重置密码/调整组）；创建：用户名 `^[a-z_][a-z0-9_-]{0,31}$`、默认建家目录、shell 来自 `/etc/shells`、主组默认同名用户组或已有非系统组、附加组限非系统组；删除默认保留家目录（删家目录额外确认）；锁定/解锁 `usermod -L/-U`；密码 `chpasswd` stdin（8~128 字符、不含换行/NUL、不落日志/回显/库、不写审计 detail）；不强制断开已有会话；全部写操作强确认 + 审计 | D0 Q4 / D1 AA 附录D.4 |
| ⚠️A9 | 用户组与 sudoers.d 规则：用户组只写 GID ≥ 1000 非系统组；组名白名单；删除组要求无成员且非任何用户主组；成员增删限普通用户与非系统组；`/etc/sudoers.d` 全量文件只读展示（标注面板管理/外部维护）；写操作仅面板管理文件（首行 `# dougong: managed sudoers`，命名 `dougong-user-<name>` / `dougong-group-<name>`，字符白名单）；结构化授权（主体用户/组 + 命令范围 ALL 或绝对路径命令 ≤16 条 + NOPASSWD）；`visudo -cf` + `visudo -c` 校验失败回滚；外部文件只读；不编辑 `/etc/sudoers` 主文件 | D0 Q4 / D1 AA 附录D.4 |
| ⚠️A10 | 安全基线巡检清单与修复范围：12 项清单（附录规则 D.2）；状态 `pass` / `info` / `risk` / `unknown`；实时只读扫描、不落库、不缓存、不自动/不定时、无历史；可一键修复 5 类（`root_ssh_login` → prohibit-password、`password_auth_enabled` → no、`permit_empty_passwords` → no、`fail2ban_status` 已装且 sshd jail 未启用 → 启用并按需启动服务、`authorized_keys_permission` → 修正 700/600/属主）；其余只提示与指引；修复复用写回管线 + 强确认 + 修复后自动复扫 | D0 Q6 / D1 AA 附录D.5 |
| ⚠️A11 | 系统安全更新口径：apt（Debian/Ubuntu）与 dnf（RHEL 9 系）；安全更新判定 apt 候选来源套件 `-security` 结尾或 Debian-Security / Ubuntu 安全源、dnf `check-update --security`；仅列安全更新（另附全部可升级数量）；默认只读本机索引不联网，管理员显式刷新索引（经 env-mgmt 系统包通道，用户主动联网，R-09 例外语义）；安装经 env-mgmt 系统包通道，安全任务 `security_update_install`（全机单在途互斥）；支持选中/全部安装；强确认含风险提示（不可自动回滚、可能影响运行中服务、不自动重启）；不自动重启，重启需求检测尽力而为（`/var/run/reboot-required` / `dnf needs-restarting -r`） | D0 Q6 / D1 AA 附录D.6 |
| ⚠️A12 | 权限键 / 只读 / 敏感数据：`security.view` / `security.manage`（分组「服务器安全」；非保留；manage 蕴含 view）；权限目录 40→42（view 17 / manage 16 / sensitive 9；readonly 16→17）；readonly 可看全部只读视图、写入口隐藏且服务端拒绝；访客不可；永不返回口令哈希、私钥、公钥原文；密码不回显/不落日志/不落审计/不落库 | D0 安全底线 / D1 AA 附录B.1 / D.7 |
| ⚠️A13 | 审计与任务台账：`security_task`（迁移 050，纯建表；动作 `fail2ban_install` / `security_update_install`；状态 `pending → running → succeeded / failed`；全机单在途互斥；重启在途置 failed 标注中断；输出尾部脱敏限长；逐包结果；不做任务取消）；其余零持久化（系统实况/配置文件为事实源；备份落 `{面板数据目录}/security-backup/`；巡检不落库）；`SEC_001~044` 错误码定稿（server-security-api.md §3.4） | D0 约束 / D1 AA 附录D.7 |
| ⚠️A14 | 跨模块协作（B.1~B.5 已同步，2026-12-26 提供方 API 文档登记）：firewall 只读端口放行查询 OHS；service-mgmt SysdGateway 复用 + 新增 `ReloadUnit` + JournalGateway；env-mgmt 系统包通道 OHS；account-auth 权限键 42 与审计字典；panel-core 菜单 `/security` | D1 AA 附录B.2 / 4.8 |
| ⚠️A15 | 菜单、路由与页面结构：菜单「服务器安全」`/security`（Permission `security.view`、Visibility [admin, readonly]、Order 710、图标 `shield`）；单页 7 页签（SSH 防护 / 登录防护 / 系统用户 / 用户组与 sudo / 安全巡检 / 安全更新 / 任务记录；定稿） | D1 AA 附录B.2 / FL |
| ⚠️A16 | 安全与工程底线：R-08；白名单路径与防符号链接逃逸；备份→临时→校验→失败回滚→reload；写操作互斥幂等；示例仅 `example.com` / `203.0.113.10`；零遥测（除用户主动刷新索引） | D0 安全底线 / D1 AA 附录D.7 |
| ⚠️A17 | 不做边界：不做 SSH 客户端/堡垒机、不做私钥生成/托管/导出、不做自定义 fail2ban filter/jail 与手动加封、不做 PAM/LDAP、不做 sysctl 调优/IDS/漏洞扫描、不做系统登录认证改造、不自动重启、不做定时巡检/历史、不做系统更新自动回滚、不编辑 sudoers 主文件、不代配第三方源、不自动断开当前会话、不提供 CLI 子命令 | D0 边界 / D1 BA 1.4 OUT |
| ⚠️A18 | 服务单元与平台差异：sshd 单元自动解析 `sshd.service` / `ssh.service`；fail2ban 单元 `fail2ban.service`；包管理器按 env-mgmt 通道探测（apt / dnf；yum 回退）；SELinux/AppArmor 检测尽力而为（不可判定 → unknown，不阻断巡检） | D1 AA 附录D.1 / D.5 / D.6 |
| 本域推导 | 写回管线统一性：所有配置文件写回（SSH / fail2ban / sudoers / authorized_keys）统一「备份 → 临时原子写 → 校验 → 失败回滚 → 生效/复核」；备份失败不写入；目标值已生效则幂等不写不重载不记审计；写操作按对象互斥 | ⚠️A3 / ⚠️A6 / ⚠️A9 / D1 AA |
| 本域推导 | 失败回滚的如实性：回滚成功/失败、回滚文件、失败阶段均在错误信息/响应中如实说明；不虚构成功、不把「校验失败」显示为「已生效」；回滚失败明确提示人工介入 | D0 安全底线 / ⚠️A3 |
| 本域推导 | 敏感字段最小暴露：列表/详情/日志/任务输出/审计 detail 均按最小字段集合返回；口令哈希只在服务端内存派生布尔后丢弃；公钥原文不返回；密码不进入任何持久介质与日志；错误消息不回显密码 | I-02 / ⚠️A8 / ⚠️A12 |
| 本域推导 | 白名单路径与符号链接防护：仅允许白名单目录/文件读写（SSH 配置与 drop-in、authorized_keys、jail.d/*.local、sudoers.d/*、fail2ban.log）；路径先规范化+真实路径校验，拒绝 `..` 穿越与符号链接逃逸；文件大小上限防读取放大 | ⚠️A5 / ⚠️A16 |
| 本域推导 | 幂等语义：SSH/Fail2ban 保存目标值相同 → `changed=false`；公钥添加重复拒绝、删除不存在报错；权限修正已合规 → 不变；解锁未锁定/锁定已锁定 / 组成员已存在或不存在 → 幂等；巡检扫描可重复；安全更新列表实时；任务不可取消，重复提交受互斥拒绝 | ⚠️A3 / ⚠️A6 / ⚠️A13 |
| 本域推导 | 平台/依赖缺失降级：sshd 未装、fail2ban 未装、firewall 无后端、shadow 不可读、journal 不可读、包通道不可用、SELinux 工具缺失等均如实提示/`unknown`/能力位，不伪造空列表或通过结论 | ⚠️A1 / ⚠️A18 |
| 本域推导 | 不自动越权动作：不自动修改防火墙规则、不自动修改 SELinux 标签、不自动重启系统或服务、不自动断开 SSH 会话、不自动删除用户文件（家目录默认保留）、不代配第三方软件源 | ⚠️A4 / ⚠️A7 / ⚠️A8 / ⚠️A11 |
| 本域推导 | 任务台账与审计一致性：任务创建与互斥判定同事务；终态与结果、审计同事务；重启恢复不虚构成功；输出尾部脱敏限长；任务列表/详情两角色可看 | ⚠️A13 |
| 本域推导 | 规则不可配置（编译期常量）：SSH 受管键集与默认值表、巡检项清单与阈值、sudoers 模板与命名规则、可修复项集合、备份保留 20 份、包名白名单、错误码/审计动作码文案（D3 已定稿）均为随面板版本迭代的编译期数据，不做用户可配 | D1 AA 附录D |

**安全模型 → FR 映射（承接 D0 安全底线与 BA/AA，不可裁剪）**：

| 防线 | 约束 | 承载 FR | 验收口径（供 Gate 1 / Gate 2） |
|------|------|---------|------------------------------|
| 一：只读观测与降级如实 | 巡检/状态/列表实时只读投影不落库；依赖缺失/平台不支持如实 `unknown`/错误，不伪造通过或空列表；巡检不修改系统 | FR-03 / FR-09 / FR-10 / FR-15 / FR-17 | 巡检前后系统零变更；依赖缺失项为 `unknown` 或按清单映射；非支持平台返回明确错误 |
| 二：权限与只读边界 | 全部接口登录会话后；读 `security.view`、写 `security.manage`+CSRF；只读用户写入口隐藏且服务端拒绝；访客不可；权限目录 40→42 | FR-01~FR-18（全部） | 只读越权所有写接口返回 AUTH_008；无权限用户不可见 `/security`；菜单权限过滤正确 |
| 三：强确认与防锁死 | 改端口/关闭关键登录方式/允许空口令/无公钥关闭密码登录/删用户/密码重置/授权/一键修复/安全更新安装均强确认；硬拒绝密码与公钥同时关闭；端口冲突硬拒绝；SSH 写前防火墙/SELinux/当前会话提示 | FR-04 / FR-05 / FR-11 / FR-12 / FR-14 / FR-16 / FR-18 | 未带确认返回强确认错误且零变更；硬拒绝组合始终拒绝；端口=面板端口拒绝；确认后仅执行确认项 |
| 四：备份→校验→失败回滚→reload | SSH/Fail2ban/sudoers/authorized_keys 写前备份（保留 20 份）；`sshd -t` / `fail2ban-client -t` / `visudo -cf`+`visudo -c` 校验；失败自动恢复备份与重载；reload/生效复核失败回滚 | FR-04 / FR-05 / FR-07 / FR-14 | 注入校验失败时文件恢复原字节、服务加载原配置、返回回滚错误；备份失败不写入 |
| 五：敏感数据零回显零落库 | 口令哈希/私钥/公钥原文/密码永不返回；密码 stdin 传递不回显不落日志/审计/库；列表仅派生布尔；错误消息不回显密码；输出尾部脱敏限长 | FR-04 / FR-05 / FR-08 / FR-09 / FR-10 / FR-12 / FR-14 / FR-16 / FR-18 | 响应/日志/审计/任务输出中敏感模式扫描零命中；密码仅内存瞬态；公钥列表只有类型/指纹/注释 |
| 六：任务互斥与审计可追溯 | `security_task` 全机单在途（互斥事务原子）；重启在途置 failed；全部变更写审计（不含敏感值）；任务受理/终态审计；幂等不重复记审计 | FR-01 / FR-02 / FR-06 / FR-18 及全部写 FR | 并发任务仅一个成功；重启恢复任务 failed 标注；审计动作码齐全（D3 定稿）；无敏感值 |
| 七：本地执行、参数数组与零外呼 | 全部外部命令参数数组（R-08）；白名单路径防穿越/符号链接；运行期零外部网络（除显式刷新软件源索引） | FR-03~FR-18（全部） | 静态扫描零 shell 拼接；路径越界/符号链接拒绝；网络侧零外呼（除 admin 显式刷新索引） |

## 第六部分：状态流转（T2）

本域有 **1 个状态机**：安全变更任务 `security_task_status`（⚠️A13，持久化，表 `security_task`，迁移号 050，纯建表）。

| 当前状态 | 目标状态 | 触发 | 备注 |
|---------|---------|------|------|
| pending | running | 后台 worker 取出任务开始执行（经 env-mgmt 系统包通道安装） | 创建即 pending（FR-06 / FR-18 受理后返回 taskId；与互斥判定同事务原子）；写 `started_at` |
| running | succeeded | 全部包安装/升级成功（`fail2ban_install`：安装成功；`security_update_install`：全部选中包成功） | 终态；逐包结果、结果摘要、`rebootRequired` 定格；输出尾部定格；终态审计 |
| running | failed | 任一包失败 / 系统包通道错误 / 包管理器非零退出 / 超时 / IO 异常 | 终态；`error` 摘要与输出尾部定格；失败阶段如实；不虚报成功 |
| running | failed | 面板重启恢复（启动扫描 running 任务） | `error`=「面板重启中断」（如实呈现；不自动重试） |
| pending | failed | 面板重启恢复（启动扫描 pending 任务） | `error`=「面板重启中断」 |

**无 pending → succeeded / pending → failed（非重启）路径**：任务必须在 worker 执行后才进入终态；不做任务取消（无 cancelled 状态）；失败重试 = 重新发起新任务（新 taskId）。

**辨析表**（易混淆项澄清，防伪状态机）：

| 易混淆项 | 辨析 | 结论 |
|---------|------|------|
| 安全基线巡检项状态 `security_check_status`（pass / info / risk / unknown） | 每次扫描实时计算的判定结论，随系统实况变化重算，不落库、无持久状态字段 | 域级判定结论/展示状态，非状态机 |
| SSH 生效配置值与受管项（`ssh_security_item`） | `sshd -T` 与配置文件的实时投影；配置变更后切换为新值，无独立生命周期 | 投影实体/配置值，非状态机 |
| SSH 公钥条目（`ssh_authorized_key`） | `authorized_keys` 文件行投影；添加=文件行新增、删除=行移除；无状态字段 | 投影实体，非状态机 |
| 系统用户锁定状态（`locked`） | 系统账号文件（`/etc/shadow`）实况字段派生布尔（`!`/`*` 前缀）；系统锁/解锁由 OS 命令改变，非面板状态机 | 投影实体字段，非独立状态机 |
| 系统用户/用户组（`system_user` / `system_group`） | OS 账号文件实况投影；创建/删除/锁定/改密为 OS 操作，无面板侧状态字段 | 投影实体，非状态机 |
| fail2ban jail 启用开关与封禁条目（`fail2ban_jail` / `fail2ban_ban`） | 配置布尔（受管 jail 文件）与 `fail2ban-client` 实况投影；封禁/解封由 fail2ban 产生/解除，无面板状态字段 | 投影实体/配置值，非状态机 |
| fail2ban 服务运行状态 | 外部 systemd 实况投影（active/inactive/failed 等） | 实况投影，非本模块状态机 |
| sudo 授权项（`sudoers_grant`） | `/etc/sudoers.d/*` 文件投影；创建/更新/删除即文件写回；无状态字段 | 投影实体，非状态机 |
| 安全更新包条目（`security_update_item`） | 包管理器索引与安全更新口径的实时查询投影；随软件源索引与系统状态变化 | 投影实体/查询结论，非状态机 |
| 巡检项一键修复逐项结果 | 同步请求内逐项执行结果（过程数据 P7）；完成后返回，不持久化 | 过程数据，非独立状态机 |
| 安全任务进度与输出尾部（执行中） | worker 运行中即时状态与输出缓冲（P7），终态定格入 `security_task.result` / `output_tail`；无独立状态字段 | 任务执行过程数据，非独立状态机 |
| 软件源索引刷新 | 管理员显式发起的单动作调用（同步请求） | 单动作，非状态机 |

**无审批类状态流转（T3 N/A 依据）**：本模块全部写操作为管理员即时发起的强确认动作（`confirmDanger` / 确认短语，D4 已定稿形态），无提交/审批角色与审批流；不安全/未确认请求在服务端同步拒绝；唯一授权边界 = 权限键判定（`security.manage`）与强确认，属访问控制/操作防护，非审批流。

**聚合根与对象分类判定摘要（详证落 domain-model.md v1.40 第一部分与第三部分）**：

- **security_task（安全变更任务）→ 聚合根（A1-A4 全过，4/4）**：A1 ✓ 一致性边界——任务记录 ↔ 执行进程 ↔ 同机单在途互斥约束 ↔ 逐包结果/输出尾部必须一致（创建 = 台账落库 + 互斥生效同事务原子；终态 = 结果与输出尾部定格 + 互斥释放同事务，且终态写审计）；A2 ✓ 全局引用——任务列表/详情按 taskId 直接寻址，FR-02 与宿主页面按 taskId 呈现与跳转；A3 ✓ 生命周期入口——FR-06（fail2ban 安装）与 FR-18（安全更新安装）提交为唯一创建入口，终态回写（含重启恢复置 failed）为唯一终结入口；A4 ✓ 状态机 `security_task_status`（pending → running → succeeded / failed）驱动 worker 执行、互斥释放与 UI 状态呈现。**落 SQLite 表 `security_task`（迁移 050，纯建表，无种子行；DDL 归 D3）**——执行事实、输出尾部与逐包结果无法从系统包管理器状态推导，必须面板自持（与 env_install_task / tool_deploy_task / app_task / migration_task 同构论证）。A1-A4 全过 4/4 → 聚合根。
- **域内对象-实体（1 + 9 投影）**：安全任务包结果（belongs to security_task，按任务 + 包名域内寻址，执行中更新、终态定格，内嵌 `result` JSON 列——域内对象-实体）；SSH 安全项（`ssh_security_item`，受管 12 键投影集合条目，键名标识；`sshd -T`/配置实况为事实源，零台账）；SSH 公钥条目（`ssh_authorized_key`，用户 + SHA256 指纹标识，`authorized_keys` 文件投影，零台账）；fail2ban jail（`fail2ban_jail`，jail 名标识，配置/实况投影，仅 sshd jail 可写参数）；fail2ban 封禁条目（`fail2ban_ban`，jail + IP 标识，实况投影，零台账）；系统用户（`system_user`，uid 标识，系统账号文件实况投影，零台账）；系统用户组（`system_group`，gid 标识，`/etc/group` 实况投影，零台账）；sudo 授权项（`sudoers_grant`，文件名标识，`/etc/sudoers.d/*` 文件投影，零台账）；安全基线巡检项（`security_check_item`，项标识 `security_check` 清单键，实时扫描投影，零台账）；安全更新包条目（`security_update_item`，包名标识，包管理器索引投影，零台账）。以上投影实体 A1-A4 均不通过（无面板侧一致性边界、无跨域聚合 ID 引用、无面板生命周期入口、无状态机——与 file_entry / systemd_service / firewall_rule / php_fpm_pool 同构判定）。
- **无值对象新增**：任务结果摘要/重启提示为 `security_task` 内嵌字段；SSH 受管键集、巡检项清单、默认值表、sudoers 模板为编译期常量（非对象）。
- **无子流程**：`fail2ban 安装` 与 `安全更新安装` 的任务状态机为 `security_task` 聚合根本体（与 env_install_task / app_task 同构判定）；SSH 写回管线（备份→`sshd -t`→回滚→reload）、fail2ban 写回管线、sudoers 写回管线（`visudo` 校验回滚）、公钥写入、巡检一键修复均为同步/后台机制链路（无独立聚合生命周期状态），不构成子流程；安全任务 worker 为后台机制链路（创建即触发，非定时调度）；无审计清理类后台子流程（security_task 台账全量保留，无定时清理）。
- **关联领域对象：无**——不持有其他业务域聚合根 ID（`requested_by` 为操作者名称/ID 快照字符串，与 audit_log 操作者口径一致；系统账号/组为 OS 实况非面板域对象；跨域协作均为 OHS 消费/被依赖，见第九部分）。

## 第七部分：查询与导出需求（T4/T5）

**查询（T4）**：

| 查询形态 | 筛选/排序维度 | 说明 |
|---------|-------------|------|
| SSH 生效配置查询 | 无筛选；返回 12 项受管键生效值、Include 文件清单、可选只读原文 | 实时只读投影（不落库）；两角色可看；`supported`/`installed` 能力位 |
| SSH 公钥列表 | 按用户（可选）筛选；条目按文件行序 | 只读投影（不落库）；用户范围 root + 普通用户；敏感字段仅类型/指纹/注释 |
| fail2ban 状态/封禁列表/日志 | 封禁列表按 jail 分组（sshd 详情 + 其他 jail 概览）；日志 `lines` 参数（≤200）与来源 | 实时只读投影；两角色可看；不可用如实提示 |
| 系统用户列表/详情 | `keyword`（用户名/UID/注释，D3 已定稿）、`filter`（all/regular/system/locked）、分页（D3 已定稿） | 系统账号文件实况投影；排序（UID 升序，D3 已定稿）；脱敏 |
| 用户组列表 | `keyword` 可选；GID 升序（D3 已定稿） | 系统账号文件实况投影 |
| sudoers.d 文件与授权摘要 | 无筛选（全量文件清单）；每条含 managed 标记与授权摘要 | 文件投影；外部文件只读展示 |
| 安全基线巡检结果 | 无服务端筛选（全量 12 项返回）；前端可按状态过滤（P1） | 实时扫描结果；不落库、不留历史 |
| 安全更新列表 | 无筛选（安全更新全量 + 其他可升级数量） | 实时读取本机索引；不缓存（D3 可评估 TTL） |
| 安全任务列表 | `action`（security_task_action）?、`status`（security_task_status）?、分页（`page`/`pageSize`）；创建时间倒序 | 台账（SQLite）；两角色可看；在途任务提示 |
| 安全任务详情 | `taskId` 定位 | 逐包结果、输出尾部、失败原因、重启提示；两角色可看 |

**导出需求（T5）**：本模块**无导出需求**（不提供用户清单、巡检结果、任务日志、安全更新列表的文件导出/下载；所有查询为页面只读展示；审计日志导出归 account-auth）。

**被引用关系（T1a）**：本模块**被其他业务域引用零项**（不向其他模块提供数据/聚合 ID 引用；`security_task` 仅本域读取）。**消费方视角**：account-auth（会话鉴权、权限键、审计写入 OHS）；panel-core（菜单/路由挂载、面板监听端口只读）；firewall（只读端口放行查询 OHS）；service-mgmt（SysdGateway 共享适配层 + `ReloadUnit` 扩展 + JournalGateway）；env-mgmt（系统包通道 OHS）；后续 help（帮助文档增补，备注项）。系统资源消费：本机 systemd / sshd / fail2ban / 系统账号文件 / sudoers / apt·dnf / SELinux·AppArmor 等（非业务域）。

## 第八部分：非功能性要求与异常场景

**N1 非功能性要求（按产品形态锁定）**：

| 维度 | 实际约束 |
|------|---------|
| 运行形态 | 斗拱面板单体 Go 服务（`api → service → adapter → store(SQLite)`）+ 内嵌 Vue 3 前端；单二进制；同机 Linux + systemd（Debian 11+ / Ubuntu 20.04+ / RHEL 9 系）；非 Linux / 无 systemd 返回不支持（不降级伪造） |
| 零遥测与网络纪律（R-09） | 除管理员显式「刷新软件源索引」（经 env-mgmt 通道 apt-get update / dnf makecache，用户主动联网）外运行期零外部网络；无 phone-home、无统计、无外部字体/脚本/CDN；SSH/fail2ban/账号/巡检/任务执行均本机操作 |
| 性能与超时 | 单依赖命令超时 5~10 秒（`sshd -t`/`sshd -T`/`fail2ban-client`/`visudo`/用户组命令等）；SSH/公钥/fail2ban/sudoers 写回链路单次目标 ≤30 秒（含校验与 reload）；巡检整体超时上限 30 秒（超时项 `unknown`）；列表读取目标 ≤2 秒；安全更新列表读取目标 ≤30 秒（包索引大时如实超时报错）；任务安装超时 ≥10 分钟（由系统包通道/D3 已定稿）；不设硬 SLA，以「不阻塞面板其他请求、超时如实报告」为约束 |
| 并发与互斥 | SSH 配置写互斥（同一时刻仅一个保存/修复）；fail2ban jail 写互斥；sudoers 写互斥；公钥写互斥；系统用户/组写操作互斥（同对象/全局范围 D3 已定稿）；安全任务全机单在途（`security_task` 部分唯一索引 + 创建事务判定）；读操作可并发；后台 worker 不与 HTTP 请求上下文绑定（独立上下文执行） |
| 数据量级 | 系统用户 ≤ 数千；每用户公钥 ≤ 数百条（`authorized_keys` ≤1 MiB）；jail ≤ 数十；封禁 IP ≤ 数千；待更新安全包 ≤ 数百；`security_task` 台账全量保留、列表分页；巡检 12 项不落库；SSH 配置原文单文件 ≤128 KiB、总量 ≤256 KiB；任务输出尾部 ≤16 KiB（截断保留尾部）；日志尾部 ≤200 行 |
| 安全 | 敏感数据零回显零落库（哈希/私钥/公钥原文/密码）；R-08 参数数组无 shell 拼接；白名单路径与 EvalSymlinks / 符号链接拒绝；备份目录 0700 / 文件 0600；输出尾部脱敏限长；请求体大小上限（D3 已定稿，如 64 KiB；公钥添加 ≤4 KiB）；CSRF（既有 CsrfGuard）；HTTPS/Cookie 会话沿既有；审计脱敏；错误消息不带内部路径与密码 |
| 可用性与降级 | 依赖不可用（sshd 未装、fail2ban 未装/未运行、firewall 无后端、shadow 不可读、journal 不可读、包通道不可用、SELinux 工具缺失）如实降级（`unknown` / `supported=false` / 明确错误 + 原因），不伪造空列表或通过；备份失败不写入；面板重启任务中断如实置 failed 并标注；回滚失败明确提示人工介入 |
| 兼容性 | sshd 单元名自动解析（`sshd.service` / `ssh.service`，⚠️A18）；包管理器 apt / dnf（yum 回退按 env-mgmt 通道探测）；SELinux / AppArmor 检测尽力而为；OpenSSH 版本差异经 `sshd -T` 输出解析；shell 清单 `/etc/shells`；`/etc/sudoers.d` 与 `visudo` 可用性；`chpasswd` / `usermod` / `groupadd` / `gpasswd` 可用性；实现期需在 Debian/Ubuntu/RHEL 实机核对命令输出与退出码（见待对齐-5） |
| 可观测性 | 审计日志（account-auth 字典）记录全部变更；`security_task` 保留输出尾部与逐包结果供排障；沿用面板 slog 日志；不新增独立日志文件 |
| 国际化 | 界面中文为主，沿用面板 i18n 机制（中文原文键 + en-US 词条）；错误码中英双语固定文案（D3 已定稿）；界面文案说人话（不使用「聚合根」「落位」等内部术语） |
| 权限与界面 | 两角色（admin / readonly）+ 自定义角色（按权限键）；只读负空间（D4 定稿）；单页 7 页签（⚠️A15）；危险动作强确认与危险等级标注（D4 已定稿） |

**N2 异常场景**：

| # | 场景 | 触发点 | 处理与返回 | 依据 |
|---|------|--------|-----------|------|
| 1 | 非 Linux / 无 systemd | 全部 | 返回 `SEC_` 平台不支持（或能力位 `supported=false` + reason），不伪造数据 | ⚠️A1 |
| 2 | sshd 未安装 | FR-03/FR-04/FR-15 | FR-03 `installed=false` 提示；FR-04 拒绝并提示；巡检 SSH 相关项 `unknown` | ⚠️A18 |
| 3 | `sshd -t` 校验失败 | FR-04 / FR-16 | 自动恢复备份（或删除新建文件）并尽力重测，返回 `SEC_` 配置校验失败已回滚（含 stderr 摘要），不 reload | ⚠️A3 |
| 4 | reload / restart 失败 | FR-04 / FR-07 | 恢复备份并尽力重载原配置，返回 `SEC_` 重载失败已回滚；如实报告服务状态 | ⚠️A3 |
| 5 | `sshd -T` 生效值与期望不一致（被其他文件抢占） | FR-04 | 恢复备份 → reload → 返回 `SEC_` 配置未生效已回滚 | ⚠️A3 |
| 6 | 主配置 Include 缺失或目录不可写 | FR-04 | 回退主配置受控块；受控块损坏/重复 → 报错不强行覆盖 | ⚠️A3 |
| 7 | 备份失败（磁盘满/权限） | FR-04/FR-05/FR-07/FR-14 | 不写入正式文件，返回 `SEC_` 备份失败 | ⚠️A3 / ⚠️A16 |
| 8 | 并发写同一配置文件 | FR-04/FR-07/FR-14 等 | 互斥锁拒绝，返回 `SEC_` 写操作进行中 | ⚠️A16 / 本域推导 |
| 9 | 目标值已生效（无变化保存） | FR-04/FR-07/FR-05/FR-12/FR-13 | 幂等返回 `changed=false`，不写不重载不记审计 | 本域推导 |
| 10 | 同时关闭密码登录与公钥登录 | FR-04 / FR-16 | 硬拒绝，返回 `SEC_` 防锁死拒绝（说明原因） | ⚠️A4 |
| 11 | 关闭密码登录但无任何可用公钥 | FR-04 / FR-16 | 强警示 + 需显式确认（`acknowledgeNoKeys`）；未确认拒绝且零变更 | ⚠️A4 |
| 12 | 新端口被占用或等于面板监听端口 | FR-04 | 硬拒绝（端口冲突/占用），零变更 | ⚠️A4 |
| 13 | 防火墙未放行新端口 / SELinux 未标注端口 | FR-04 | 作为风险项要求强确认（不自动修改），提示去防火墙或执行建议命令 | ⚠️A4 |
| 14 | 当前存在 SSH 活跃会话 | FR-04 | 风险提示并需强确认；不自动断开当前会话 | ⚠️A4 |
| 15 | 公钥格式无效 / 类型不支持 / 含 options 或证书 | FR-05 | 返回 `SEC_` 公钥格式无效（字段级错误），不写入 | ⚠️A5 |
| 16 | 公钥指纹重复 | FR-05 | 返回 `SEC_` 公钥重复，不写入 | ⚠️A5 |
| 17 | 公钥用户受保护/不存在、home 不可读、符号链接 | FR-05 | 返回对应 `SEC_` 错误（用户不存在/受保护/路径异常），不触碰文件 | ⚠️A5 |
| 18 | `authorized_keys` 过大（>1 MiB）或权限异常 | FR-05 | 如实报错；权限异常可经修正通道处理；符号链接不自动修 | ⚠️A5 |
| 19 | fail2ban 未安装 | FR-07/FR-08/FR-09 | FR-07 拒绝并提示安装；FR-08 拒绝；FR-09 `installed=false`；巡检 `fail2ban_status` risk（附指引） | ⚠️A7 |
| 20 | fail2ban 未运行 | FR-08 / FR-14 等 | 如实提示服务未运行；不返回正常空列表 | ⚠️A7 |
| 21 | `fail2ban-client -t` 校验失败 | FR-07 | 恢复备份，返回 `SEC_` 配置校验失败已回滚（含 stderr 摘要），不重启 | ⚠️A6 |
| 22 | `fail2ban-client` 命令失败/超时/输出格式差异 | FR-07/FR-08/FR-09 | 如实报错或解析失败提示，不伪造封禁列表/状态 | ⚠️A18 |
| 23 | 解封 IP 格式非法或当前未封禁 | FR-08 | 格式非法 → SEC_001 fields；未封禁 → `SEC_` 封禁记录不存在 | ⚠️A6 |
| 24 | 安装 fail2ban 时包通道不可用或 EPEL 未启用 | FR-06 / FR-01 | 通道不可用拒绝受理；任务 failed 附原因（不代配第三方源） | ⚠️A7 |
| 25 | 存在在途安全任务 | FR-06 / FR-18 / FR-01 | 拒绝受理并返回在途 `taskId`（`SEC_` 任务互斥） | ⚠️A13 |
| 26 | 任务执行失败 / 超时 / dpkg 中断态 | FR-01 / FR-02 | 任务 `failed` + `error` + `outputTail`，如实呈现；不自动重试、不取消 | ⚠️A13 |
| 27 | 面板重启时任务在途 | FR-01 / FR-02 | 启动恢复置 `failed`（error=面板重启中断），审计留痕；详情标注「已中断」 | ⚠️A13 |
| 28 | 用户名非法 / 已存在 | FR-11 | SEC_001 fields / `SEC_` 用户已存在 | ⚠️A8 |
| 29 | shell 不在 `/etc/shells` / 主组或附加组不存在或为系统组 | FR-11 | SEC_001 fields / `SEC_` 校验失败（说明原因） | ⚠️A8 |
| 30 | 删除 root / 系统账号；锁定或重置其密码 | FR-11 / FR-12 | `SEC_` 用户受保护（硬拒绝） | ⚠️A8 |
| 31 | 删除用户时存在活动登录会话 | FR-11 | 风险提示并要求确认（硬拒或确认后执行，D3/D4 已定稿） | ⚠️A8 |
| 32 | 删除家目录未带额外确认 | FR-11 | `SEC_` 需强确认（不执行删除） | ⚠️A8 |
| 33 | 密码不合规（长度/换行/NUL/空白） | FR-12 | SEC_001 fields（不回显密码）；不调用 chpasswd | ⚠️A8 |
| 34 | `chpasswd` 失败/超时；用户已锁定/未锁定 | FR-12 | `SEC_` 密码重置失败（不含密码）；锁定/解锁幂等 `changed=false` | ⚠️A8 |
| 35 | 组名非法/已存在/为系统组/非空/为主组 | FR-13 | 分别返回 SEC_001 fields / `SEC_` 组已存在 / 受保护 / 非空 / 主组保护 | ⚠️A9 |
| 36 | 组成员操作用户不存在/受保护/系统组 | FR-13 | `SEC_` 用户不存在 / 受保护 / 组受保护 | ⚠️A9 |
| 37 | sudoers.d 不存在 / 文件名非法 / 外部文件不可改 / 主体不存在 / 命令非法 | FR-14 | 明确 `SEC_` 或 SEC_001 字段错误，不写文件 | ⚠️A9 |
| 38 | `visudo -cf` 临时文件校验失败 | FR-14 | 删除临时文件，正式文件不动，返回 `SEC_` sudo 授权校验失败（含 stderr 摘要） | ⚠️A9 |
| 39 | `visudo -c` 全量校验失败 | FR-14 | 恢复备份/删除新建文件并尽力重校验，返回 `SEC_` sudo 配置校验失败已回滚 | ⚠️A9 |
| 40 | 巡检依赖不可用（firewall 无后端、shadow 不可读、SELinux 工具缺失、安全更新检查失败） | FR-15 | 对应项 `unknown` + 原因（或按清单映射），其余项照常返回；不伪造 pass | ⚠️A10 / ⚠️A18 |
| 41 | 请求一键修复含不可修复项/未知项/未确认 | FR-16 | SEC_001 fields / `SEC_` 校验失败 / `SEC_` 强确认必需；零变更 | ⚠️A10 |
| 42 | 一键修复中某项写回失败 | FR-16 | 该项 failed（含回滚结论），继续其余项，不改写为成功；最后复扫如实呈现 | ⚠️A10 |
| 43 | 系统包通道不可用/不支持包管理器 | FR-17 / FR-18 / FR-01 | `SEC_` 系统包通道不可用（带 reason），不返回空列表/不建任务 | ⚠️A11 |
| 44 | 无待更新安全包 / 请求安装的包不在安全更新列表 | FR-17 / FR-18 | 列表空正常返回（`securityUpdates=[]`）；FR-18 返回 `SEC_` 无可安装安全更新 / 校验失败，不建任务 | ⚠️A11 |
| 45 | 刷新软件源索引失败（网络/源配置） | FR-17 | 返回 `SEC_` 软件源索引刷新失败 + 原因；原列表检查仍可单独调用 | ⚠️A11 |
| 46 | 安全更新安装确认缺失 | FR-18 | `SEC_` 强确认必需（返回包清单与风险提示标识），不建任务 | ⚠️A11 |
| 47 | 未登录 / 无权限 / 只读越权 | 全部 | 未登录由既有会话守卫拒绝（AUTH_001/002/008 等）；无 `security.view` → AUTH_008；只读写接口 → AUTH_008（附缺失权限键） | ADR-018 / ADR-044 |
| 48 | 非法请求字段（未知枚举/类型错误/分页越界/超长字符串） | 全部 | 字段级校验错误（SEC_001 / 独立 SEC_ 校验错误 D3 已定稿），不执行 | R-14 |
| 49 | 只读用户进入 `/security` | 页面 | 可看只读视图（敏感字段脱敏），全部写按钮/表单隐藏（负空间）；服务端写接口仍拒绝 | ADR-018 |
| 50 | 刷新索引时的并发 / 长耗时 | FR-17 | 同步调用受超时约束（≤30 秒目标）；超时如实报错（不标记成功）；不阻塞其他请求（HTTP 并发由既有框架处理） | N1 性能 |

**N3 业务规则细节**：见第五部分规则汇总；补充校验/计算/一致性规则——① SSH 受管键生效值统一从 `sshd -T` 解析（键名大小写不敏感；未出现键按 sshd 默认语义表补全，默认值表 D3 固化）；② SSH 写入优先 drop-in 且以 `sshd -T` 复核生效（防 first-match 被抢占），主配置回退仅写受控块并保留其余行原样；③ 端口校验顺序：类型/范围 → 面板端口冲突 → 占用检测 → 防火墙放行（risk）→ SELinux 标签（risk）→ 当前会话（risk）→ 强确认校验；④ 高风险动作集合与强确认标识在服务端权威定义，前端只呈递不判定；⑤ 硬拒绝组合（密码与公钥同时关闭、端口=面板端口、删除受保护账号、删除系统组等）不受确认绕过；⑥ 公钥指纹统一 SHA256（`ssh-keygen -lf` 输出或等价 Go `ssh.FingerprintSHA256`），判重按指纹；⑦ 公钥类型白名单与 `ssh_key_type` 枚举完全一致；对象/证书/options 一律拒绝；⑧ 密码长度按字符数（UTF-8 码点）计，8~128，不含 `\r`/`\n`/NUL，非全空白；⑨ sudoers 文件名由主体类型与主体名确定性生成（`dougong-user-<name>` / `dougong-group-<name>`），同一主体仅一个面板管理文件（更新即替换）；命令列表排序去重后渲染；⑩ sudoers 模板固定首行 `# dougong: managed sudoers`、主体 `ALL=(ALL)`、NOPASSWD 可选、命令以 `, ` 连接；`visudo -cf` 校验临时文件（0600）→ 原子 rename → `visudo -c` 全量校验；⑪ 备份目录 `{面板数据目录}/security-backup/{sshd,ssh,fail2ban,sudoers}/<yyyyMMdd-HHmmss>/<原文件名>`（目录 0700 / 文件 0600）；每目标文件保留最近 20 份（写入时裁剪最旧；同秒时间戳冲突处理 D3 已定稿如毫秒/序号）；⑫ fail2ban 受管文件只写 `[sshd]` 段受管键；参数值规范化（整数、true/false、ignoreip 空格分隔）；⑬ 巡检 12 项判定阈值与状态映射严格按附录规则 D.2；`unknown` 不算通过；汇总计数 = 各状态条数之和（12）；⑭ 安全更新判定：apt 以候选版本来源套件名 `-security` 结尾或 Origin 为 `Debian-Security` / Ubuntu 安全源为准，dnf 以 `--security` 结果为准；只返回安全更新，另计其他可升级数量；⑮ 任务状态机迁移：创建 pending → worker running → 终态 succeeded/failed；重启恢复 pending/running → failed；终态不可逆；包名校验以服务端当前安全更新列表为准（不信任前端）；⑯ 权限键：`security.view`（view，非保留，无蕴含）、`security.manage`（manage，非保留，蕴含 `security.view`）；菜单 Permission=`security.view`；⑰ 输出尾部/日志尾部限长与截断标注、脱敏规则（任何疑似密码/密钥行替换/省略，D3 已定稿正则）；⑱ 全部状态与响应不含 `/etc/shadow` 哈希/私钥/公钥原文/密码。

**N4 历史需求**：全部变更类操作写审计日志（account-auth，保留 90 天，可按权限查看/导出——审计导出归 account-auth），提供变更追溯与操作者留痕；`security_task` 任务台账全量保留（列表分页、详情保留逐包结果/输出尾部/失败原因/重启提示，可追溯执行历史）；SSH/fail2ban/sudoers 写回前备份保留最近 20 份（文件事实源，供自动回滚与排障人工回退；不提供面板内手动恢复界面）；巡检结果不保留历史（按 ⚠️A10 设计默认，如后续需历史经 D2 复核 + 迁移 051 起）；系统用户/组/公钥/配置变更的「当前状态」以操作系统实况为准（无面板台账历史，由审计日志承担历史追溯）；面板重启后任务中断事实保留在任务记录中。

## 第九部分：假设与待对齐项

**跨业务域集成（Step 9）**：

| 模式 | 集成点 | 说明 |
|------|--------|------|
| 遵奉者 | 会话鉴权与只读边界（account-auth S-03 / S-03-04） | 全部接口位于登录会话后（R-02，Cookie + CSRF）；读接口 `RequirePerm(security.view)`、写接口 `RequirePerm(security.manage)` + CSRF；只读越界拒绝（AUTH_008）；权限键 `security.view` / `security.manage` 入权限目录 40→42（内置 readonly 16→17）——B.1 已同步（api-account-auth.md v2.14，2026-12-26） |
| OHS（消费，account-auth S-04） | 审计写入接口 | 全部变更类操作写审计（R-03，detail 脱敏不含敏感值）；审计动作码与 object_type 以 server-security-api.md §3.4 为准（23 码）——B.1 已同步（api-account-auth.md v2.14 审计字典 259→282，2026-12-26） |
| OHS（消费，B.2 已同步） | panel-core 菜单/路由挂载与面板监听端口只读 | 菜单项 `security`（Permission `security.view` / Title 服务器安全 / Path `/security` / Icon `shield` / Order 710 / Visibility [admin, readonly]）、前端路由 `/security`；面板监听端口经 `internal/config` 进程内只读直读（FR-04 端口冲突校验）；B.2 已同步（api-panel-core.md v3.10，2026-12-26） |
| OHS（消费，B.3 已同步） | firewall 只读端口放行查询（`FirewallAllowanceGateway`，进程内） | 按端口/协议查询当前后端放行状态与匹配规则摘要 + 监听端口与放行对照（复用 S-43-02 口径）；用于 FR-04 防锁死检查与 FR-15 `open_ports_firewall` 巡检项；不新增/修改规则写入；签名（`PortAllowStatus` / `ListenPortComparison`）见 api-firewall.md v1.4（B.3 已同步，2026-12-26） |
| 共享适配层 + OHS（消费，B.4 已同步） | service-mgmt `SysdGateway` / `JournalGateway`（进程内） | `SysdGateway` 复用 GetUnit / StartUnit / StopUnit / RestartUnit / EnableUnit / DisableUnit + **新增 `ReloadUnit(ctx, name)`**（sshd reload 优先与回退依据）；`JournalGateway.Read` 用于 FR-09 日志回退（unit=`fail2ban.service`）；非业务域集成（共享适配层资产）；签名见 api-service-mgmt.md v1.3（B.4 已同步，2026-12-26） |
| OHS（消费，B.5 已同步） | env-mgmt 系统包通道（`SystemPackageGateway`，进程内） | `DetectSystemChannel` / `RefreshIndex` / `ListUpgradable`（含来源字段）/ `InstallSystemPackages`（参数数组、非交互、输出尾部）/ `QueryInstalled`；用于 FR-06 fail2ban 安装、FR-17 检查与刷新索引、FR-18 安全更新安装（经 FR-01 后台执行）；不做环境台账变更、不新增 env_type；签名见 api-env-mgmt.md v1.15（B.5 已同步，2026-12-26） |
| 共享内核 | 枚举池 + 既有枚举 | `ssh_permit_root_login` / `ssh_key_type` / `security_check_status` / `security_task_action` / `security_task_status`（D2 定稿）+ `security_check_fix_result` / `security_task_package_result`（D3 新增定稿）共 7 项入池；复用 `package_manager_family`（apt / dnf / yum）、`panel_role`、`audit_result`、`audit_action`、`audit_source` 等既有枚举（不扩值） |
| ACL（防腐层） | 不适用（无外部业务系统对接） | 系统命令与文件（sshd、fail2ban、useradd/usermod/userdel/groupadd/groupdel/gpasswd/chpasswd、visudo、apt/dnf、SELinux/AppArmor）为本机系统组件/既有适配层通道；唯一联网为管理员显式刷新软件源索引（经 env-mgmt 本地包管理器通道，R-09 用户主动例外，面板零遥测） |
| 本机资源（非业务域） | systemd、Linux 账号文件、sshd/fail2ban 配置与命令、sudoers、apt/dnf、SELinux/AppArmor | 经本机命令（R-08 参数数组）与白名单文件读写访问；系统账号文件实况读取口径复用 `internal/adapter/sysuser` 并扩展 group/shadow 派生；不通过 HTTP 跨模块自调用 |
| 备注（后续） | help 帮助文档增补 | 后续帮助文档增补「服务器安全」功能手册与 `SEC_` 错误码释义（已在 help 侧记为后续文档增补备注项；本轮不修改 help 产物） |

**过程数据分类**（前置过滤，均不入领域对象清单）：

| 数据项 | 类别 | 处理方式 |
|--------|------|---------|
| 列表查询条件（用户搜索/筛选、任务筛选、日志行数、分页参数）、IP 输入、用户名/组名输入 | P1 查询条件 | 请求参数校验后使用，不落库 |
| SSH 生效值展示、巡检项状态/证据/建议/汇总、安全更新列表、封禁列表、任务状态时间线、权限状态显示、剩余天/失败原因展示 | P2 展示数据 / P7 计算中间值 | 读时派生；不持久化（任务结果与输出尾部属 security_task 持久字段） |
| 页签切换、编辑表单未保存态、确认弹层开关、密码输入框（不落 localStorage）、复制提示、加载/空/错误态、折叠展开 | P3 UI 交互状态 / P6 平台托管（会话与权限） | 前端临时状态；密码不写任何持久存储；会话与权限判定结果由 account-auth 提供 |
| 各接口请求/响应 DTO、分页包装、错误字段结构、任务结果 JSON 结构 | P4 请求/响应结构 | 接口传输载体；任务结果入 security_task.result 列 |
| 跨模块 OHS 调用载荷（firewall 查询、env-mgmt 包清单/安装输出、SysdGateway 结果、审计 Entry） | P5 集成载荷 | 进程内调用参数；审计载荷脱敏后入 audit_log |
| 会话/登录态、权限键判定结果、CSRF token | P6 平台托管 | account-auth 提供；不构成对象状态 |
| 任务执行中输出尾部缓冲（终态定格入 output_tail）、巡检中间结果、包索引解析中间态、SSH 配置解析中间态、备份目录文件、`sshd -T` 原文解析中间态、conf 备份 | P7 计算中间值 / 文件系统事实源 | 执行中内存态；备份文件为存储载体（非领域对象）；数据库表清单、任务结果列除外均不落库 |
| 编译期常量：SSH 受管键集/白名单/默认值表、巡检项清单/阈值/状态映射、可修复项集合、sudoers 模板与命名规则、包名白名单、备份保留 20 份、日志/输出限长、错误码与审计动作码文案（D3 已定稿）、命令参数模板 | 编译期常量（随面板版本迭代，非用户可配） | 不入领域对象清单；D3 已定稿载体（常量表/配置） |
| 备份文件（`{面板数据目录}/security-backup/`）与任务输出尾部文件载体 | 文件系统事实源 / 存储载体 | 非领域对象；备份用于回滚与排障人工回退，不提供界面恢复 |
| `security_task`、安全任务包结果、SSH 安全项、SSH 公钥条目、fail2ban jail、fail2ban 封禁条目、系统用户、系统用户组、sudo 授权项、安全基线巡检项、安全更新包条目 | 领域对象（聚合根/域内实体/投影实体） | 见 domain-model.md v1.40 第三部分（显式建模；仅 security_task 落 SQLite） |

**假设与待对齐清单**：

| 编号 | 内容 | 状态 |
|------|------|------|
| 待对齐-1 | API 与契约（D3）：路径 `/security/{resource}/{action}` 三段式、请求/响应 DTO、错误码 `SEC_001~044`、审计动作码 23 码与 object_type、`security_task` 表 DDL（迁移 050）、OHS 契约签名（B.1~B.5）、前端调用契约 | **已落定（D3，2026-12-26）**：`server-security-api.md` v1.0（41 接口、SEC_001~044、D-01~D-27、23 审计码、迁移 050 DDL、B.1~B.5 签名）+ `server-security-frontend-contract.md` v1.0 |
| 待对齐-2 | 交互与页面（D4）：`/security` 单页 7 页签、图标 `shield`、两步强确认、任务 2s 轮询、只读负空间、空态/错误态文案 | **已落定（D4，2026-12-26）**：admin/readonly 双 PageSpec（`interaction/admin/server-security/server-security.md`、`interaction/readonly/server-security/server-security.md`）；41 Action 与 API 一一对应；图标 `shield` 定稿 |
| 待对齐-3 | 跨模块待同步项 B.1~B.5：account-auth、panel-core、firewall、service-mgmt、env-mgmt 提供方登记 | **已同步（2026-12-26）**：B.1~B.5 已在提供方 API 文档登记并记入更新记录（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）；详见 server-security-api.md §3.6 与 AA 附录B.2 |
| 待对齐-4 | ⚠️A1~A18 设计默认（全部）与 D4 交互确认默认 | **已确认（2026-12-26 用户睡前授权自动确认（临时规则））**：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认；原默认文字保留，改判需同步 BA/AA/FL/PRD/domain-model/枚举池 |
| 待对齐-5 | 实现期实机核对项（Linux 实机）：sshd 单元名、`sshd -T` 默认输出与键名、`fail2ban-client` 输出格式、`apt-cache policy` 来源判定、`dnf check-update --security`、`chpasswd`/`useradd`/`userdel`/`visudo` 版本差异、`/var/run/reboot-required`、SELinux/AppArmor/`who`/`lastlog`/`ss` | **保留（实现期实机核对，不阻塞设计）**：B/F 代码阶段以测试替身 + Linux 实机冒烟核对 |
| 说明 | 枚举 7 项定稿：`ssh_permit_root_login` / `ssh_key_type` / `security_check_status` / `security_task_action` / `security_task_status`（D2 定稿）+ `security_check_fix_result` / `security_task_package_result`（D3 新增定稿）；复用 `package_manager_family` 等既有枚举（不扩值） | 枚举池同步 |
| 说明 | 存储与迁移：仅 `security_task` 落 SQLite（迁移 050，纯建表、无种子行；DDL 见 server-security-api.md §5.3）；其余零持久化（系统实况/配置文件为事实源；备份落 `{面板数据目录}/security-backup/`；巡检不落库）；错误码 `SEC_001~044` 定稿 | 存储与错误码声明 |
| 说明 | 不提供 CLI 子命令（⚠️A17）；无访客面；不新增保留权限（`security.view` / `security.manage` 均非保留）；示例仅 `example.com` / `203.0.113.10` | 范围声明 |
| 说明 | 巡检不做定时、不落库、无历史（⚠️A10）；如需后续引入历史/定时，另立增量并占用迁移 051+ | 口径声明 |

## 附录：PRD 完备性检查报告

**功能类型**：配置与运维操作型 + 异步任务台账型 + 集成对接型——SSH 安全配置结构化编辑与写回管线、`authorized_keys` 公钥管理、fail2ban sshd jail 管理与观测、Linux 系统用户/组/sudoers.d/密码治理、安全基线巡检与一键修复、系统安全更新检查与安装、安全变更任务台账（1 聚合根 + 1 状态机）；集成对接 = firewall / service-mgmt / env-mgmt / account-auth / panel-core 进程内 OHS 与本机系统组件（无外部业务系统 ACL）。

### 第一层：通用必检项 G1-G5

| # | 检查项 | 结果 | 依据 |
|---|--------|------|------|
| G1 | 业务目标 | ✅ | 第一部分：补齐面板 SSH 安全防护、fail2ban 登录防护、Linux 系统用户与权限、安全巡检与加固/系统更新空白；解决什么问题、为谁（管理员/只读用户）、安全底线与模块分界明确 |
| G2 | 功能范围 | ✅ | 第二部分：IN 19 项（覆盖 AA 全部 18 子模块 + 跨模块登记）/ OUT 21 项（明确不做什么与归属） |
| G3 | 角色定义 | ✅ | 第三部分：管理员（admin，`security.manage` + `security.view`）/ 只读用户（readonly，`security.view`）/ 自定义角色（按权限键）；无访客面；敏感数据两角色均不返回；权限键 40→42 与只读边界 |
| G4 | 领域对象 | ✅ | domain-model.md v1.40：1 聚合根（security_task）+ 1 域内对象-实体（安全任务包结果）+ 9 投影实体（SSH 安全项 / SSH 公钥条目 / fail2ban jail / fail2ban 封禁条目 / 系统用户 / 系统用户组 / sudo 授权项 / 安全基线巡检项 / 安全更新包条目）；无值对象新增、无子流程、无关联领域对象；1 状态机（security_task_status） |
| G5 | 对象关系 | ✅ | domain-model.md「与上级关系」列：安全任务包结果隶属 security_task 聚合（按任务 + 包名域内寻址，内嵌 result JSON）；其余 9 投影实体为投影集合条目（零台账、无聚合根守门），其中安全基线巡检项独立投影、无父子隶属；SSH 公钥条目/系统用户/系统用户组/sudo 授权项/安全更新包条目均为系统实况投影、无跨域聚合 ID 引用 |

### 第二层：按类型必检项 T

| # | 检查项 | 适用性 | 结果 | 依据 |
|---|--------|--------|------|------|
| T1 | 业务字段 | 适用（台账/配置投影型） | ✅ | domain-model.md v1.40 第三部分 11 行对象核心业务字段与关键枚举字段；FR-01~FR-18 输入/输出（SSH 受管 12 项、公钥字段、jail 参数、用户/组字段、sudo 授权字段、巡检项字段、安全更新包字段、任务字段） |
| T1a | 被引用关系 | 适用 | ✅ | 第七部分：被引用零项（不向其他模块提供数据/聚合 ID 引用）；消费方视角 6 条（account-auth / panel-core / firewall / service-mgmt / env-mgmt / help 备注）+ 本机系统组件 |
| T2 | 状态流转 | 适用（1 状态机） | ✅ | 第六部分：`security_task_status` pending → running → succeeded / failed（终态不可逆、重新发起=新任务、全机单在途互斥、重启恢复置 failed）；辨析 13 项（巡检状态/投影实体/服务实态/修复结果等非状态机）；无审批流（T3 N/A 依据同节） |
| T3 | 审批规则 | 无审批语义 | ➖ N/A | 第六部分：全部写操作为管理员强确认即时动作；硬拒/强确认属访问控制与操作防护，无提交/审批角色与审批流 |
| T4 | 查询筛选条件 | 适用（查询型） | ✅ | 第七部分：SSH 生效配置、SSH 公钥列表、fail2ban 状态/封禁/日志、系统用户列表/详情、用户组列表、sudoers 文件摘要、巡检结果、安全更新列表、安全任务列表/详情十类查询与筛选/排序/分页维度 |
| T5 | 导出需求 | 无导出 | ➖ N/A | 第七部分：无导出需求（不提供用户清单/巡检结果/任务日志/安全更新列表导出；审计导出归 account-auth） |
| T6 | 对接系统 | 适用（集成对接型） | ✅ | 第九部分：account-auth（会话/权限键/审计）、panel-core（菜单/路由/监听端口）、firewall（只读放行查询 OHS）、service-mgmt（SysdGateway 复用 + `ReloadUnit` 扩展 + JournalGateway）、env-mgmt（系统包通道 OHS）、本机系统组件（sshd/fail2ban/账号文件/sudoers/apt·dnf/SELinux·AppArmor）；无外部业务系统（ACL 不适用，仅用户主动刷新索引例外） |
| T7 | 数据映射 | 适用（映射与投影） | ✅ | FR-03~FR-18 与第九部分：`sshd -T` 输出→受管 12 项生效值；配置文件/drop-in→原文与受管块；`authorized_keys` 行→公钥投影（类型/指纹/注释）；`fail2ban-client` 输出→jail/封禁投影；系统账号文件→用户/组投影（派生布尔）；`sudoers.d` 文件→授权摘要；包管理器索引/输出→安全更新包与任务包结果；OHS DTO→本域模型（firewall/env-mgmt/service-mgmt） |
| T8 | 幂等策略 | 适用 | ✅ | 第五部分本域推导 + 各 FR：SSH/fail2ban 保存目标值相同 `changed=false`；公钥查重/删除不存在报错；权限修正已合规不变；锁定解锁/组成员幂等；巡检扫描可重复；安全任务全机单在途互斥且失败重试=新任务；重复提交/重启恢复如实处理；不缓存、不自动刷新索引 |
| T9 | 输入输出规格 | 适用（工具/操作/页面） | ✅ | FR-01~FR-18 每 FR 的输入、处理、输出、异常路径；第 8 部分 N2 50 个异常场景；校验规则（端口/枚举/数值范围/用户名/组名/公钥/IP/命令/包名/文件名）与错误处理 |

### 第三层：加分项 N1-N4

| # | 检查项 | 结果 | 说明 |
|---|--------|------|------|
| N1 | 非功能性要求 | ✅（按产品形态锁定） | 单二进制 + SQLite、同机 Linux+systemd、零遥测（除显式刷新索引）、性能/超时目标、并发与互斥（配置写锁 + 任务单在途）、数据量级、安全（脱敏/参数数组/白名单路径/文件权限）、降级如实、兼容性（单元名/包管理器/SELinux/AppArmor）、可观测性、i18n、两角色权限与只读负空间；具体接口/字段/DDL/交互归 D3/D4（待对齐-1/2） |
| N2 | 异常场景 | ✅ | 50 个异常场景（见第八部分 N2 表，涵盖平台/依赖缺失、校验失败回滚、reload/生效失败回滚、备份失败、并发写、幂等、防锁死、敏感校验、封禁/安装/任务互斥/重启中断、用户组保护、visudo 校验回滚、巡检降级/修复失败、包通道/更新/刷新失败、权限与字段校验等） |
| N3 | 业务规则细节 | ✅ | 第五部分规则汇总（R-03 / R-08 / R-09 / R-14 / ADR-018 / ADR-026 / ADR-044 / I-02 + ⚠️A1~A18 + 本域推导 11 条）+ 安全模型七道防线→FR 映射 + N3 补充校验/一致性规则 18 条 |
| N4 | 历史需求 | ✅ | 全部变更写审计（account-auth 保留 90 天）；`security_task` 台账全量保留（逐包结果/输出尾部/失败原因/重启提示）；写前备份保留 20 份（文件事实源）；巡检不保留历史（⚠️A10）；当前状态以 OS 实况为准，历史变更由审计追溯 |

### 检查结论

```
## PRD 完备性检查 — 通过

功能类型：配置与运维操作型 + 异步任务台账型 + 集成对接型（SSH 安全配置/公钥管理、fail2ban sshd jail 管理、Linux 系统用户/组/sudoers 治理、安全基线巡检与一键修复、系统安全更新、安全变更任务台账；1 聚合根 security_task / 1 状态机 security_task_status / 迁移 050）
检查项：G 5/5 通过；T 适用项 8/8 通过（T1/T1a/T2/T4/T6/T7/T8/T9，T3/T5 N/A 有据）；N 4/4

可进入 API 设计阶段（D3，本技能 d3-api.md）
```

### 本次变更影响范围（D1/D2 成文 + Gate 1 WARN 修复轮回填 D3/D4 落定结果）

| 影响面 | 结论 |
|--------|------|
| 领域模型 | **新增 server-security 业务域（支撑域，domain-model 第 18 个业务域〔业务架构聚合视图第 17 个业务域〕；AA 层 C-18 为核心业务域为战术建模深度判定，不改变战略分层）**：1 聚合根 `security_task`（迁移 050，纯建表，状态机 `security_task_status`）+ 1 域内对象-实体 安全任务包结果 + 9 投影实体（SSH 安全项 / SSH 公钥条目 / fail2ban jail / fail2ban 封禁条目 / 系统用户 / 系统用户组 / sudo 授权项 / 安全基线巡检项 / 安全更新包条目）；无子流程；无关联领域对象；1 状态机；domain-model.md v1.40 |
| 已有接口 | 无变更（本模块为新模块，D3 新增 41 个 `/security/{resource}/{action}` 接口：读 15 GET + 写 26 POST，见 server-security-api.md §5.1）；panel-core 新增菜单项 `security`（Permission `security.view`、Order 710、Icon `shield`、Visibility [admin, readonly]）与前端路由 `/security` 为接入登记（B.2 已同步，api-panel-core.md v3.10），非 HTTP API 变更 |
| 状态流转 | 1 个状态机 `security_task_status`（pending → running → succeeded / failed；终态不可逆、重新发起=新任务、全机单在途互斥、重启恢复置 failed）；无审批流；13 项辨析为非状态机 |
| 枚举 | 7 项定稿入池：`ssh_permit_root_login`（4 值）/ `ssh_key_type`（7 值）/ `security_check_status`（4 值）/ `security_task_action`（2 值）/ `security_task_status`（4 值）D2 定稿 + `security_check_fix_result`（4 值）/ `security_task_package_result`（3 值）D3 新增定稿；复用 `package_manager_family` / `panel_role` / `audit_result` / `audit_action` / `audit_source` 等既有枚举（不扩值） |
| 错误码 | `SEC_001~044` 共 44 个定稿（全局唯一；错误码矩阵见 server-security-api.md §3.4）；鉴权/CSRF/越界复用 AUTH_001/002/003/008、限流复用 RATE_LIMITED；审计字典新增 23 个动作码（已入 api-account-auth.md v2.14 §3.4） |
| 存储/迁移 | **迁移 050**：新增 `security_task` 表（纯建表、无种子行，12 列 + 3 索引含全机单在途部分唯一索引；DDL 见 server-security-api.md §5.3）；其余零持久化（系统账号/配置文件/包实况为事实源；备份落 `{面板数据目录}/security-backup/` 文件事实源；巡检不落库） |
| 跨模块 | B.1 account-auth（权限键 40→42、readonly 16→17、审计字典 23 码）；B.2 panel-core（菜单/路由、面板监听端口只读既有）；B.3 firewall（只读端口放行查询 OHS）；B.4 service-mgmt（SysdGateway 复用 + `ReloadUnit` 扩展 + JournalGateway）；B.5 env-mgmt（系统包通道 OHS）；**均已于 2026-12-26 在提供方 API 文档同步登记（已同步）**；help 后续增补为备注项 |
| 审计 | 新增 23 个审计动作码定稿（server-security-api.md §3.4：sshd_config_updated / ssh_key_added / ssh_key_deleted / ssh_key_permission_fixed / fail2ban_jail_updated / fail2ban_service_changed / fail2ban_ban_removed / system_user_created / system_user_deleted / system_user_locked / system_user_unlocked / system_user_password_reset / system_group_created / system_group_deleted / system_group_member_added / system_group_member_removed / sudo_grant_created / sudo_grant_updated / sudo_grant_deleted / security_check_fixed / security_update_index_refreshed / security_task_created / security_task_finished；已入 api-account-auth.md v2.14 §3.4 审计字典 259→282） |

## 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0（Gate 1 WARN 自动修复轮，不升版本） | 2026-12-26 | Gate 1 第 1 轮 WARN 自动修复（W-01/W-03/W-04/W-05 + 默认确认 + 跨模块同步）：待对齐-1~5 状态列按 D3/D4 落定结果回填（41 接口、SEC_001~044、D-01~D-27、23 审计码、7 项枚举定稿、7 页签、两步强确认、2s 轮询、图标 `shield`、B.1~B.5 已同步）；下游路径改 `server-security-api.md` 与 admin/readonly PageSpec 实际路径；跨业务域集成（B.1~B.5 已同步、图标 `shield`、共享内核 7 项枚举）与变更影响范围回填；⚠️A1~A18 按 2026-12-26 用户睡前授权临时规则自动确认（全部按默认口径确认）；原默认文字保留 |
| v1.0 | 2026-12-26 | 初始生成：基于 D0 澄清报告 d0-clarification-server-security-2026-12-26.md（Q1~Q8 用户结论）与 D1 三文档 v1.0（BA/AA/FL；⚠️A1~A18 设计默认——2026-12-26 用户睡前授权自动确认（临时规则）：全部按默认口径确认）成文；FR-01~18 一一对应 AA 18 个子模块（机制型 1：FR-01；UI 型 17：FR-02~18），每 FR 写清角色、输入/处理/输出/异常路径；IN 19 项 / OUT 21 项；两类角色 + 自定义角色定义（无访客面；`security.view` / `security.manage`；只读脱敏）；第五部分规则汇总（R-03 / R-08 / R-09 / R-14 / ADR-018 / ADR-026 / ADR-044 / I-02 + ⚠️A1~A18 + 本域推导 11 条）+ 安全模型七道防线→FR 映射；第六部分 1 状态机 `security_task_status` + 13 项辨析 + 聚合根/对象判定摘要（1 聚合根 + 1 域内实体 + 9 投影实体；无子流程、无关联领域对象）；第七部分 10 类查询/无导出/被引用关系；第八部分 N1 锁定项/N2 50 异常场景/N3 规则细节/N4 历史需求；第九部分跨业务域集成/过程数据分类/待对齐 5 项与 4 项说明；PRD 完备性检查通过（G 5/5、T 适用 8/8〔T3/T5 N/A 有据〕、N 4/4）；领域建模同步 domain-model.md v1.40（server-security 支撑域 + 1 聚合根 security_task〔迁移 050〕+ 1 域内对象-实体 + 9 投影实体 + 无子流程/无关联领域对象 + 1 状态机）；枚举 7 项定稿入池（5 项 D2 + 2 项 D3）；迁移 050；跨模块 B.1~B.5 已同步 |
