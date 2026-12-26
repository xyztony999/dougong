# D0 需求澄清 — 服务器安全（server-security）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-26 |
| 入口 | `/pipeline` 工作流模式；按新模块 `server-security` 冷启动；默认计划 + Gate WARN 暂停等确认 |
| 模块 | `server-security`（新模块，暂定名，D1 可复核确认；覆盖 SSH 安全防护、fail2ban 登录防护、Linux 系统用户与权限、安全巡检与加固） |
| 版本目标 | 下一功能版本由发版时另行决定；本轮只做到 Gate 2 与交付报告，不自动提交/推送/发版 |
| 执行方式 | 工作流模式（引擎通用工作流 `pipeline-generic.dwf.ts`）；执行注册表取引擎默认（design/gate1/gate2 会话内，backend/frontend 子代理）；**等 help 流水线（run dwfrun-81266c0a-2d0d-455a-93da-1cf7eec95c83）结束后再启动** |

## 1. 需求原文（用户指定）

> 哦对了，现在面板功能里有做 ssh 安全防护这块吗（ssh 端口、密钥、fail2ban 等）以及服务器系统安全管理这块？

（入口前已答现状：当前**没有** SSH 安全防护与独立的服务器系统安全管理模块；用户随后选择把该能力作为新模块启动流水线并确认范围。）

## 2. 现状盘点（入口回答，2026-12-26 实查）

- **空白**：`fail2ban` 全仓 0 命中；`sshd_config` / `authorized_keys` / `sudoers` / `/etc/ssh` 配置管理 0 命中；无 SSH 密钥管理；无 Linux 系统用户/用户组/sudo 管理界面；无安全基线巡检与系统安全更新能力。
- **相邻但不覆盖的既有能力**（新模块应复用与协作，不重复造轮子）：
  - 防火墙模块（`/firewall`，api-firewall.md）：ufw / firewalld 规则与能力矩阵（端口 / 来源 / 服务 / 富规则 / 区域 / 转发 / geo / 出站）；可放行 SSH 端口但不改 sshd 配置，也无 fail2ban；
  - 服务管理（`/services`，api-service-mgmt.md）：systemd 单元查看 / 启停 / 重启 / 自启 / 日志（`SysdGateway` / `JournalGateway`）；可操作 `sshd.service` 但只是通用启停；
  - 终端（`/terminal`，api-terminal.md）：浏览器内 Web Shell（xterm.js + PTY），不是 SSH 客户端/服务端配置管理；`sysuser` 仅只读列出系统登录用户；
  - 面板自身安全（account-auth / panel-core）：面板账号、会话、角色权限、审计、TOTP 两步验证、安全入口路径、HTTPS 证书、限流——属「面板安全」，不是「服务器系统安全」；
  - 数据库 Compass 引导里的 SSH 端口转发说明只是常量文案。

## 3. 用户澄清结论（2026-12-26）

| # | 问题 | 用户结论 |
|---|------|---------|
| Q1 | 是否启动新模块流水线 | **启动**新模块流水线（暂名 `server-security`，服务器安全） |
| Q2 | 功能范围（多选全选） | ① SSH 安全防护；② fail2ban 登录防护；③ Linux 系统用户与权限；④ 安全巡检与加固（含系统安全更新） |
| Q3 | SSH 配置与密钥管理程度 | **结构化编辑 + 校验回滚**：管理常用安全项（端口、PermitRootLogin、PasswordAuthentication、PubkeyAuthentication、PermitEmptyPasswords、MaxAuthTries、AllowUsers/DenyUsers 等），优先写 drop-in 并兼容 Include 目录；改前备份、`sshd -t` 校验失败自动回滚、重载前检查防火墙放行与当前连接防锁死；`authorized_keys` 公钥管理（指纹/注释查看、粘贴公钥、删除、权限校验，不显示私钥） |
| Q4 | Linux 系统用户与权限程度 | **用户/组/sudo/密码管理**：查看/创建/删除 Linux 系统用户（家目录、登录 shell）、锁定/解锁、用户组维护、`sudoers.d` 授权项管理、重置密码（stdin 传入、不落日志不回显）；全部管理员 + 强确认 + 审计 |
| Q5 | fail2ban 边界 | **sshd jail 基础管理**：安装（经 env-mgmt 包管理器通道或检测已装）/启停、sshd jail 参数（enabled / maxretry / findtime / bantime / ignoreip）、封禁列表查看与解封、状态与日志；不做自定义 filter/jail 编辑 |
| Q6 | 安全巡检与加固程度 | **巡检 + 修复 + 安全更新**：安全基线巡检（空口令、多余 UID 0、root SSH 登录、密码登录、SSH 端口、开放端口与防火墙对照、待更新安全补丁、SELinux/AppArmor 状态、fail2ban 状态等）+ 逐项结果与一键修复（仅安全项）+ 系统安全更新列表与强确认安装（apt/dnf） |
| Q7 | 执行方式与排期 | 工作流模式；默认计划；Gate WARN 暂停等确认；**等 help 流水线跑完再启动** |
| Q8 | 阶段计划 | 默认计划（D1 架构 → D2 PRD → D3 契约 → D4 交互 → Gate 1 → 后端∥前端代码 → 构建门禁 → Gate 2 → 交付报告） |

## 4. 模块定位与边界（设计默认口径，Gate 1 可复核）

- **定位**：新模块 `server-security` 负责同机 Linux 服务器的 SSH 安全配置、登录防护（fail2ban）、Linux 系统用户/组/sudo/密码管理、安全基线巡检与加固/安全更新；不改变面板既有模块职责；复用既有模块能力并登记跨模块契约。
- **与既有模块协作**：
  - **firewall（既有）**：SSH 端口变更 / 放行状态检查与联动（只读查询或经提供方 OHS）；不替代防火墙模块，端口规则的日常增删仍归 firewall；
  - **service-mgmt（既有）**：systemd 单元操作与日志（`sshd.service` / `fail2ban.service`；复用 SysdGateway / JournalGateway 或提供方 OHS）；
  - **env-mgmt（既有）**：包管理器通道（安装 fail2ban、系统安全更新；复用 envpack 通道，需提供方契约同步）；
  - **account-auth（既有）**：面板鉴权、权限键与审计；新增权限键（如 `security.view` / `security.manage`）须登记权限目录并同步角色测试（当前 40 键 / readonly 16 键）；
  - **panel-core（既有）**：菜单与路由挂载（`/security`，菜单名/图标/Order 归 D4）；沿用 admin 全权、readonly 可查看（敏感字段脱敏），访客不可；
  - **help（既有，规划中）**：后续帮助文档可增补安全模块说明；本轮不修改 help 产物，跨模块待同步项在 D1 标注。
- **范围细化**：
  - **SSH 安全防护（S-103 起）**：
    - 探测 sshd 安装/运行状态、配置解析（兼容 Include 与 `sshd_config.d` drop-in）、`sshd -T` 生效值读取与只读原文查看；
    - 常用安全项结构化编辑（端口、PermitRootLogin、PasswordAuthentication、PubkeyAuthentication、PermitEmptyPasswords、MaxAuthTries、AllowUsers/DenyUsers 等，D1 定完整清单）；写 drop-in 优先，改前备份、`sshd -t` 校验失败自动回滚、reload 优先（必要时重启）、失败回滚与生效状态提示；
    - 防锁死：改端口/禁用密码登录/禁 root 前强确认与当前会话风险提示；检测防火墙新端口放行与 SELinux 端口标签（如适用）并提示；不自动断开当前会话；
    - `authorized_keys` 公钥管理（root 与系统用户，D1 定 UID 范围）：查看公钥类型/指纹/注释、粘贴添加、删除、重复校验、`~/.ssh` 700 / `authorized_keys` 600 权限校验与修正；**永不显示/导出私钥**。
  - **fail2ban 登录防护**：探测安装与运行状态；安装/启停（经 env-mgmt 包管理器通道或检测已装）；sshd jail 参数（enabled/maxretry/findtime/bantime/ignoreip）；封禁列表查看与解封；状态与日志；不做自定义 filter / jail 编辑。
  - **Linux 系统用户与权限**：
    - 用户列表/详情（UID/GID、家目录、登录 shell、锁定状态、所属组、sudo 权限来源、SSH 公钥指纹摘要）；
    - 创建/删除用户（家目录、登录 shell、主组/附加组；强确认；保护 root 与系统关键账号）、锁定/解锁、用户组维护（创建/删除/成员）、`sudoers.d` 授权项管理（`visudo -c` 校验，失败回滚）、重置密码（stdin 传入、不落日志、不回显、不落库）；
    - 不做：sudoers 主文件直接编辑、PAM/LDAP/AD/SSSD 集成、系统用户配额/磁盘配额联动。
  - **安全巡检与加固**：
    - 基线项（D1 定完整清单）：空口令/无密码锁定、多余 UID 0、root SSH 登录、密码登录开启、SSH 端口/监听、开放端口与防火墙放行对照、待更新安全补丁、SELinux/AppArmor 状态、fail2ban 状态、authorized_keys 权限等；
    - 逐项输出状态（通过 / 提示 / 风险）、证据、建议与是否可一键修复；一键修复仅覆盖安全项且强确认、可复核/回滚；只读巡检不改系统；
    - 系统安全更新：列出待更新安全包（apt/dnf 安全更新口径），强确认后经 env-mgmt 包管理器通道安装；**不自动重启系统/服务**，需要重启时如实提示；更新不可自动回滚需明确风险提示；
    - 巡检默认实时只读扫描（是否落库/定时巡检/历史 D1/D3 定；如需持久化则迁移号 050 起）。
- **不做 / 边界**：
  - 不替代 firewall / service-mgmt / env-mgmt 的既有职责；不在本模块增删防火墙常规规则（SSH 端口联动方式 D1 定）；
  - 不做 SSH 客户端/远程连接管理、跨机批量 SSH、堡垒机；不做 SSH 私钥托管/导出/生成（D1 可评估生成密钥对，但不导出私钥）；
  - 不做 fail2ban 自定义 filter/jail 文件编辑；不管理非 sshd 的 jail（D1 可定是否只读展示全部 jail 状态）；
  - 不做 PAM/LDAP/AD、不做内核参数 sysctl 调优、不做文件完整性/IDS/漏洞扫描器；不做系统登录认证改造；
  - 不自动重启系统/内核；不做「一键全部加固」无确认批量执行；不修改面板自身账号/会话/安全入口；
  - 非 Linux / 无 systemd 不支持（明确提示/错误码，沿既有平台检测口径）。
- **安全底线**：
  - 仅管理员（admin）可写；readonly 可查看状态/配置摘要（敏感字段脱敏；密码、私钥、公钥原文按需只显示指纹/类型/注释）；不新增访客面；
  - 所有变更写审计（对象、动作、结果；不含敏感值）；密码重置不落日志、不回显、不落库；
  - 外部命令一律参数数组（R-08 禁 shell 拼接）；仅允许白名单路径（`/etc/ssh/sshd_config`、`/etc/ssh/sshd_config.d/*.conf`、`authorized_keys`、`/etc/sudoers.d/*` 等），防路径穿越/符号链接逃逸；
  - 文件写入统一「备份 → 写临时 → 校验（`sshd -t` / `visudo -c` / 配置解析）→ 失败回滚 → reload」管线；SSH 关键变更防锁死（校验失败不生效、提示当前连接风险、检查防火墙/SELinux 端口）；写操作互斥、幂等、可追溯；
  - 示例仅 `example.com` / `203.0.113.10`；不写真实服务器信息。

## 5. 约束

- 服务器配置信息、真实域名、IP、凭据不得进入仓库、设计文档或工作流产物；示例一律 `example.com` / `203.0.113.10`。
- 新增迁移号从 **050** 起（049 已被 migration 占用；help 零迁移未占用；以设计时 `backend/internal/store/migrations/` 实际最大编号为准）；错误码前缀 `SEC_`（已核对未被占用；编号与中英双语消息 D2/D3 定，需与其他错误码全局唯一）；新模块子模块编码自 **S-103** 起顺延（help 已用到 S-102）；新增枚举登记 `01-solution/04-business-enum.md`；新增权限键（如 `security.view` / `security.manage`）须登记 account-auth 文档、权限目录与角色计数测试；菜单/路由归 panel-core 登记并列为跨模块待同步项。
- 每个阶段产物归档后更新 `profiles/dougong-panel/workspace/INDEX.md`；领域模型变更时运行 `engine-cli doccenter` 刷新 `doc-center.json`。
- Gate 1 / Gate 2 为 WARN 时暂停，等用户确认后继续；FAIL 阻断修复。
- 本轮不自动 commit / push / release；`backend/web/dist`、`frontend/dist`、`site/dist` 等构建产物不入库（除非仓库既有策略要求）。
- **依赖 help 流水线**：等 help 流水线（run `dwfrun-81266c0a-2d0d-455a-93da-1cf7eec95c83`）结束后再启动本流水线；启动前重读 help 与 migration 产物（模块/编码占用、权限键计数、错误码族、菜单 Order、帮助内容入口）并纳入。

## 6. 留待设计阶段给出默认口径（Gate 1 WARN 时确认）

- 模块名 `server-security` 最终确认；子模块编码 S-103 起划分（SSH / fail2ban / 系统用户 / 巡检加固）；权限键命名/类别/分组与权限目录计数（40→42 等）与角色测试同步；菜单名称/图标/Order。
- sshd 配置写入策略：drop-in 文件路径（如 `/etc/ssh/sshd_config.d/99-dougong.conf`）与 main config 结构化编辑边界、Include 检测、`sshd -T` 输出解析、reload vs restart、SELinux 端口标签（semanage）处理、备份保留策略与回滚粒度。
- authorized_keys 管理范围（root / UID≥1000 / 系统用户）、公钥格式校验与注释、重复键判定、权限修复策略、是否支持导入文件。
- fail2ban 安装/启用经 env-mgmt 包管理器通道的跨模块契约、已装未装判定、jail 配置落点（`jail.d/sshd.local` 等）、参数校验、`fail2ban-client` 命令封装与封禁列表解析、解封语义。
- Linux 用户操作细节：允许操作的 UID 范围与 root/系统账号保护、新建用户默认组与 shell 白名单、删除用户家目录保留策略（默认保留/强确认）、`sudoers.d` 文件命名/模板/`visudo -c` 校验与回滚、密码策略与 stdin 传递方式、用户组管理、用户列表附加信息（登录会话/最后登录）。
- 巡检项清单与判定阈值、一键修复覆盖范围（可修/只提示）、系统更新口径（仅安全更新 vs 全部；apt/dnf 预演；失败处理；不自动重启）、巡检是否定时/落库/历史（默认实时只读，如需任务表则迁移 050+）。
- 跨模块 OHS 契约（firewall 端口规则查询/放行、service-mgmt 单元与日志、env-mgmt 包管理器/安全更新、account-auth 权限键、panel-core 菜单/路由）与提供方文档同步轮安排。
- 页面结构（`/security` 单页多页签 vs 多路由）、读写分离/只读视角、强确认交互（危险操作确认短语/二次确认 D4 定）、危险等级标注。
- 错误码 `SEC_` 族编号与文案；审计动作码清单；新增枚举（如巡检状态/风险等级/SSH 认证方式等）登记。
- 是否需要 CLI 命令（如 `dougong security ...`）：D0 未要求，默认不做，如 D1 评估有明确价值可在 Gate 1 提出。
