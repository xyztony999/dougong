# 斗拱面板 服务器安全（server-security）API 设计

| 属性 | 值 |
|------|-----|
| 版本 | v1.0 |
| 状态 | 已定稿（D3 初始生成；⚠️A1~A18 设计默认——**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认**；跨模块 B.1~B.5 已于 2026-12-26 在提供方 API 文档同步登记（已同步）；枚举 5 项 D2 定稿 + 2 项 D3 新增定稿；Gate 1 WARN 自动修复轮已回填） |
| 最后更新 | 2026-12-26（**Gate 1 WARN 自动修复轮（W-03/W-04/W-05/W-06/W-07/W-08 + 默认确认 + 跨模块同步，不升版本）**：D-17/D-23/D-27 与 §3.5/§3.6 按已落定结果回填（图标 `shield`、B.1~B.5 已同步）；§4.2.2 校验顺序按 ssh/update 明细统一（幂等先于确认，不要求 confirmDanger 直接 changed=false）；§3.4 常量表补 `SECURITY_SSH_DEFAULTS`；§4.4.2 不变量编号笔误订正为 `I-21`；§4.1.1 补「无标签池、无独立操作日志表」说明；§4.2.1 `SECURITY_SSH_DEFAULTS` 定稿口径、§3.5 页签/2s 轮询/图标定稿；⚠️A1~A18 按用户睡前临时规则自动确认；6.1 追加本行；见 6.1）；2026-12-26（v1.0 首次生成：基于 prd-server-security.md v1.0（FR-01~18，PRD 完备性检查 G 5/5·T 8/8·N 4/4）、domain-model.md v1.40（server-security 支撑域；聚合根 security_task，迁移 050 预留；1 域内对象-实体 安全任务包结果；9 投影实体；无子流程；无关联领域对象；状态机 security_task_status 四态）、D1 三文档 v1.0（BA/AA/FL；⚠️A1~A18）与既有模块 API 契约；41 个 HTTP 接口（读 15 GET：task/list·detail、ssh/status·config、ssh-key/list、fail2ban/status·logs、jail/get、ban/list、user/list·detail、group/list、sudo/list、check/scan、update/list；写 26 POST：ssh/update、ssh-key/add·delete·fix-permissions、fail2ban/install·start·stop·restart·enable·disable、jail/update、ban/unban、user/create·delete·lock·unlock·reset-password、group/create·delete·add-member·remove-member、sudo/save·delete、check/fix、update/refresh·install）；1 表 DDL `security_task`（迁移 050，纯建表）；44 错误码 SEC_001~044（全局唯一）；23 审计动作码；5 项 D2 定稿枚举引用 + 2 项 D3 新增枚举（security_check_fix_result / security_task_package_result）定稿入池；27 项设计决策 D-01~D-27；前端调用契约见 §3.5 与 `server-security-frontend-contract.md`；M1~M5 机械自检与 GL 逐条核查见 §6.4/§6.5；§6.1 含初次变更摘要） |
| 输入 | prd-server-security.md v1.0（FR-01~18；⚠️A1~A18 设计默认——2026-12-26 用户睡前授权临时确认：全部按默认口径确认）、domain-model.md v1.40（聚合根 security_task、域内对象-实体 security_task_package_result、9 投影实体 ssh_security_item / ssh_authorized_key / fail2ban_jail / fail2ban_ban / system_user / system_group / sudoers_grant / security_check_item / security_update_item；无子流程；无关联领域对象；1 状态机 security_task_status）、D1 三文档 v1.0（business-arch-server-security.md / application-arch-server-security.md / function-list-server-security.md；AA 附录B.2 跨模块契约 B.1~B.5 已同步〔2026-12-26 提供方 API 文档登记〕）、workspace/01-solution/04-business-enum.md（ssh_permit_root_login / ssh_key_type / security_check_status / security_task_action / security_task_status 定稿 + D3 新增 security_check_fix_result / security_task_package_result 定稿；package_manager_family / panel_role / audit_action / audit_result / audit_source 等既有引用）、backend-02-api-conventions.md（go-vue3 栈规约）、既有模块 API 契约（api-account-auth.md v2.14 §C/§D/§3.4、api-panel-core.md v3.10、api-firewall.md v1.4、api-service-mgmt.md v1.3、api-env-mgmt.md v1.15、api-terminal.md、domain-model v1.40） |
| 接口规约 | 栈规约 backend-02-api-conventions.md（go-vue3）；**项目级统一偏差（沿既有 16 模块先例）**：响应包络字段为 `message`（栈规约 §1 `msg` 的项目级偏差）、路径为三段式 `/security/{resource}/{action}`（无 `/api/v1` 前缀，栈规约 §3 REST 形态的项目级裁剪，G1-08）、分页为 `page`（1 起）/`pageSize`（默认 20 上限 100）+ `{items,total,page,pageSize}`（栈规约 §4 `pageNum`/`records` 的项目级偏差）；认证=HttpOnly Cookie 会话 `dg_session` + `X-CSRF-Token`（复用 account-auth）；鉴权=权限键 `security.view` / `security.manage`（B.1 已同步）；持久化=单表 `security_task`（迁移 050）+ 面板数据目录 `security-backup/` 文件事实源（非台账）；外部命令参数数组（R-08）；零外部网络（除管理员显式刷新软件源索引） |

## 1. 模块设计概述

### 1.1 业务背景及目标

服务器安全（server-security）是斗拱面板的同机 Linux 服务器安全模块（D0 澄清 2026-12-26 Q1~Q8；prd-server-security.md v1.0）：① SSH 安全防护（12 个受管安全项结构化编辑 + drop-in 优先写入/备份/`sshd -t` 校验失败自动回滚/reload/`sshd -T` 生效复核 + 防锁死检查；root 与普通登录用户 `authorized_keys` 公钥管理）；② fail2ban 登录防护（安装与启停、sshd jail 5 参数、封禁列表与解封、状态与日志；不做自定义 filter/jail）；③ Linux 系统用户与权限（用户查看/创建/删除/锁定解锁/密码重置、用户组维护、`sudoers.d` 面板管理文件结构化授权；root 与系统账号保护）；④ 安全巡检与加固（12 项实时只读基线巡检 + 5 类可修复项一键修复；apt/dnf 系统安全更新检查与强确认异步安装，不自动重启）；以及承载 `fail2ban 安装` 与 `安全更新安装` 两类耗时变更的 `security_task` 异步任务台账（迁移 050，四态状态机、全机单在途互斥、重启中断如实置 failed）。服务对象：管理员（admin，`security.manage` + `security.view`）执行全部配置与变更；只读用户（readonly，`security.view`）查看全部只读视图（敏感字段脱敏）；无访客面。安全底线：仅管理员写；只读隐藏写入口且服务端拒绝（ADR-018）；全部变更写审计（R-03，detail 不含口令/密码/公钥原文/私钥）；外部命令参数数组（R-08）；白名单路径与防符号链接逃逸；写入统一「备份 → 临时原子写 → 校验 → 失败自动回滚 → reload/复核」；敏感数据零回显零落库（I-02）；零遥测（除管理员显式刷新软件源索引）。

### 1.2 边界说明

| 项 | 说明 |
|----|------|
| 本模块做 | SSH 环境识别与生效配置查看（S-103-01，FR-03）；SSH 安全项结构化编辑与防锁死（S-103-02，FR-04）；SSH 访问公钥管理（S-103-03，FR-05）；fail2ban 安装与启停（S-104-01，FR-06）、sshd jail 参数配置（S-104-02，FR-07）、封禁列表查看与解封（S-104-03，FR-08）、运行状态与日志查看（S-104-04，FR-09）；系统用户列表与详情查看（S-105-01，FR-10）、创建与删除（S-105-02，FR-11）、锁定解锁与密码重置（S-105-03，FR-12）；用户组查看与维护（S-106-01，FR-13）、sudoers.d 授权项管理（S-106-02，FR-14）；安全基线巡检扫描（S-107-01，FR-15）、巡检项一键修复（S-107-02，FR-16）；安全更新检查与列表（S-108-01，FR-17）、安全更新安装（S-108-02，FR-18）；安全变更任务受理与执行（C-18-01，FR-01，机制型，由 FR-06/FR-18 触发）与任务跟踪（C-18-02，FR-02） |
| 本模块不做（接口边界） | ① SSH 客户端/远程连接/跨机批量/堡垒机；② SSH 私钥生成、私钥托管/导出、导入公钥文件/批量导入；③ fail2ban 自定义 filter/jail 编辑、非 sshd jail 配置与解封、手动加封；④ PAM/LDAP/AD/SSSD、系统登录认证改造、用户配额；⑤ `/etc/sudoers` 主文件编辑、外部维护 sudoers.d 文件改写；⑥ 自动增删防火墙规则、自动修改 SELinux 标签；⑦ 自动重启系统或服务、系统更新自动回滚；⑧ 「一键全部加固」无确认批量执行、定时巡检/巡检历史/巡检落库；⑨ 内核参数 sysctl 调优、文件完整性/IDS/漏洞扫描；⑩ 自动断开当前 SSH 会话；⑪ 代配第三方软件源；⑫ 任务取消/任务自动重试；⑬ 历史配置备份手动恢复界面；⑭ 修改面板自身账号/会话/角色/安全入口/HTTPS；⑮ CLI 子命令；⑯ 非 Linux/无 systemd 支持；⑰ 文件导出/数据批量导出；⑱ 防火墙规则增删、systemd 服务清单治理、系统包索引/安装通道本体、Linux 账号底层能力实现（分别归 firewall / service-mgmt / env-mgmt / 本机系统）；⑲ 帮助文档 `help` 同步（后续轮） |
| 与存储的关系 | SQLite 单表 `security_task`（迁移 050，纯建表；`package_names` / `result` 为 JSON 文本列）；备份文件落 `{面板数据目录}/security-backup/{sshd,ssh,fail2ban,sudoers}/<yyyyMMdd-HHmmss>/<原文件名>`（文件事实源、每目标保留最近 20 份，目录 0700/文件 0600，非台账）；SSH/fail2ban/系统账号/sudoers/安全更新/巡检均为系统实况只读投影（零台账）；无 MQ、无领域事件；审计经 account-auth `AuditService.Record`（出站 OHS） |

### 1.3 设计决策

| # | 决策 | 理由 |
|---|------|------|
| D-01 | **资源段与路径**：域前缀 `/security`；全部接口三段式 `/security/{resource}/{action}`；资源段 `task` / `ssh` / `ssh-key` / `fail2ban` / `jail` / `ban` / `user` / `group` / `sudo` / `check` / `update`，共 **41 接口**（读 15 GET + 写 26 POST）；不引入 `/api/v1` 前缀 | 三段式硬约束（G1-08 / backend-02 §3 项目级裁剪）；资源段与 FR/领域对象对应、单词小写连字符；与既有 16 模块同构（/env、/migration、/firewall） |
| D-02 | **项目级响应/分页/可空口径**：成功 `{"code":0,"message":"ok","data":{...}}`（HTTP 200）；失败 `code` 为错误符号串（`SEC_xxx` / 复用的 `AUTH_xxx` / `RATE_LIMITED`），`message` 人读可操作提示，`data` 可带 `fields`/`risks`/`reason` 等载荷；分页参数 `page`（1 起，默认 1）/`pageSize`（默认 20，上限 100，越界 SEC_001），响应 `{items,total,page,pageSize}`；时间一律 RFC3339 UTC；字段 camelCase；可空字段显式 `\|null`（无 omitempty，JSON null ≠ TS undefined）；布尔 true/false | 全项目同一契约（backend-02 §1/§4 项目级偏差登记，沿既有模块先例）；前端 http.ts 按 `String(env.code)` 比对符号串 |
| D-03 | **任务台账单表与全机互斥**：`security_task` 单表（迁移 050，5.3 DDL）；动作 `security_task_action`（fail2ban_install / security_update_install）、状态 `security_task_status`（pending / running / succeeded / failed）；`package_names` / `result` 为 TEXT JSON 列（无子表、无 FK）；**全机同一时刻至多一个在途安全任务**（部分唯一表达式索引 `idx_security_task_inflight ON security_task(status IN ('pending','running')) WHERE status IN ('pending','running')` + 创建事务内判定双保险）；任务创建（pending）即落库并同步返回 taskId；worker 后台执行；面板启动扫描 `pending` / `running` 孤儿任务置 `failed`（error=「面板重启中断」；I-04）；任务台账全量保留、不建清理任务、不做任务取消 | PRD FR-01/02 / ⚠️A13；domain-model v1.40 security_task 聚合根；沿 env_install_task / tool_deploy_task / app_task / migration_task 台账先例 |
| D-04 | **任务状态机与错误文本**：`pending → running → succeeded / failed`；终态不可逆、重新发起=新任务；`running` 与遗留 `pending` 重启恢复 `failed`（error=「面板重启中断」，无 SEC_ 前缀）；执行期失败写入 `task.error` 文本 = `SEC_043: <中文固定消息>[: <reason>]`（fail2ban 安装失败）或 `SEC_044: <中文固定消息>[: <reason>]`（安全更新安装失败），脱敏；不做部分成功（`succeeded` 仅全部包成功；任一失败 = `failed`） | PRD FR-01 第六部分 / ⚠️A13；与 env/dbtools/app/migration 任务状态机同构 |
| D-05 | **系统包通道 OHS 消费（B.5 已同步）**：`fail2ban 安装` 与 `系统安全更新` 的包查询/安装全部经 env-mgmt 进程内 OHS `SystemPackageGateway`（§3.6）；本模块**不直接调用 apt/dnf**（除 D-15 预检/判定所需只读信息由通道返回）；worker 以独立后台上下文调用 `InstallSystemPackages(ctx, names, onOutput)`（apt 非交互 + `--force-confdef --force-confold`、dnf `-y`；参数数组 R-08；超时 `SECURITY_INSTALL_TIMEOUT=600s`）；包名白名单 `^[a-z0-9][a-z0-9+.-]{0,127}$` 且在服务端重新核对（安全更新须属于当前 FR-17 列表；fail2ban 固定 `fail2ban`）；输出尾部截断脱敏（`SECURITY_TASK_OUTPUT_TAIL_LINES=200` / `SECURITY_TASK_OUTPUT_TAIL_MAX_BYTES=16384`，保留尾部） | PRD FR-01/06/17/18 / ⚠️A7/A11/A13；D1 AA 附录B.2 B.5；不新增 env_type、不改 env-mgmt 台账；安全更新口径与任务台账归本域 |
| D-06 | **SSH 受管键集与写回策略**：仅托管 12 个受管键（§4.2.1 表：port / permitRootLogin / passwordAuthentication / pubkeyAuthentication / permitEmptyPasswords / maxAuthTries / maxSessions / loginGraceTime / clientAliveInterval / clientAliveCountMax / allowUsers / denyUsers）；其余 sshd 指令只读；**优先写 drop-in** `/etc/ssh/sshd_config.d/00-dougong.conf`（检测主配置 `Include` 是否覆盖该目录且可写、排序最前；写入后以 `sshd -T` 复核受管键生效值等于期望值）；无 Include 或目录未被加载时回退主配置 `/etc/ssh/sshd_config` 受控块（`# BEGIN dougong managed` / `# END dougong managed`，保留其余行原样；受控块损坏/重复 → 拒绝覆盖）；统一管线：改前备份 → 临时文件同目录原子写 → `sshd -t` 校验 → 失败恢复备份并报错 → reload（`SysdGateway.ReloadUnit` 优先；不支持/失败回退 `RestartUnit`）→ `sshd -T` 生效复核 → 服务状态确认；reload/重启失败与生效不一致均自动回滚（错误 SEC_007/008/009；回滚失败 SEC_010）；目标值已生效 → `changed=false` 幂等（不写不重载不记审计）；写互斥 SEC_003；备份目录 `{面板数据目录}/security-backup/sshd/<yyyyMMdd-HHmmss>/`，每目标保留最近 20 份 | PRD FR-04 / ⚠️A2/A3/A16；D1 AA 附录D.1；沿 R-06 安全写入先例 |
| D-07 | **SSH 防锁死口径**：改端口 / 关闭密码登录 / 关闭公钥登录 / 关闭 root 登录（PermitRootLogin=no 或 prohibit-password）/ 允许空口令（PermitEmptyPasswords=yes）/ 允许 root 登录（PermitRootLogin=yes）为高风险动作，须 `confirmDanger=true`（缺失 → SEC_004，data.risks 返回风险项供前端二次确认弹层）；**硬拒绝**（不受 confirmDanger 绕过）：合并生效值后 `passwordAuthentication=no` 且 `pubkeyAuthentication=no` → SEC_011；新端口被占用或等于面板监听端口 → SEC_012（data.reason=in_use / panel_port）；关闭密码登录且未检测到任何可用公钥 → 强警示并要求 `acknowledgeNoKeys=true`（缺失 → SEC_004 data.needNoKeysAck=true；探测失败按「无」从严）；改端口前只读检查防火墙放行（firewall OHS，B.3）与 SELinux 端口标签（`getenforce` + `semanage port -l`，尽力而为）并读取当前 SSH 活跃会话（`who`/`ss`），仅作为 risk 提示与强确认依据，**不自动修改防火墙规则/SELinux 标签、不自动断开当前会话** | PRD FR-04 / ⚠️A4；D1 AA 附录D.1；防火墙规则日常治理仍归 firewall |
| D-08 | **SSH 访问公钥管理**：范围 root（UID 0）+ 普通登录用户（UID 1000~65533）；路径 `<home>/.ssh/authorized_keys`（home 取自 `/etc/passwd`，白名单根 + EvalSymlinks 防穿越；`.ssh` / authorized_keys 为符号链接 → 拒绝 SEC_017）；列表仅返回密钥类型（`ssh_key_type`） / SHA256 指纹 / 注释 / 行号 / 权限状态，**不返回公钥原文、永不接触私钥**；粘贴添加单行纯公钥（≤4 KiB，类型白名单 `ssh_key_type`，拒绝 ssh-dss、证书与任何 options，同指纹重复 SEC_015，格式/类型/options 非法 SEC_014）；按指纹删除（不存在 SEC_016）；权限校验与修正（`.ssh` 700 / `authorized_keys` 600 / 属主 user:主组；符号链接不自动修）；写入前备份到 `{面板数据目录}/security-backup/ssh/<yyyyMMdd-HHmmss>/`（保留 20 份）；写操作均须 `confirmDanger=true`（SEC_004）；不做密钥生成、私钥托管/导出、文件导入 | PRD FR-05 / ⚠️A5；D1 AA 附录D.2；敏感数据零回显 I-02 |
| D-09 | **fail2ban 安装、启停与日志**：已装判定=可执行文件 `fail2ban-client` 存在 + `fail2ban.service` 单元存在；未装安装走 `security_task` 动作 `fail2ban_install`（经 B.5 系统包通道，不代配第三方源；RHEL 需 EPEL 否则任务 failed 附原因）；已装重复安装 → code 0 `{alreadyInstalled:true, taskId:null}` 不建任务不记审计；启停/重启/开机自启经 `SysdGateway`（`fail2ban.service`）；状态读 `GetUnit` + `fail2ban-client status`（未运行/命令失败时 `jailsAvailable=false` + `jailsReason`，不伪造空列表正常）；日志优先白名单文件 `/var/log/fail2ban.log`（常规文件非符号链接，读尾部 ≤2 MiB 后取最后 ≤200 行），不可读回退 `JournalGateway.Read(ctx,"fail2ban.service",...,limit)`，仍不可读 → `unavailable=true` + reason；日志响应注明 `source` file/journal；只读接口不写审计 | PRD FR-06/09 / ⚠️A7/A18；D1 AA 附录D.3 |
| D-10 | **sshd jail 参数配置**：仅 5 参数 `enabled`（bool）/ `maxretry`（int 1~20）/ `findtime`（int 60~31536000 秒）/ `bantime`（int 60~31536000 秒，不提供 -1 永久封禁）/ `ignoreip`（数组 ≤64 项，每项合法 IPv4/IPv6/CIDR）；落点 `/etc/fail2ban/jail.d/99-dougong-sshd.local`（仅 `[sshd]` 段受管键，值规范化）；读取优先受管文件 + fail2ban 默认语义回显（默认值表 D3 固化，见 §4.3.1）；写回链：备份 `security-backup/fail2ban/`（保留 20 份）→ 原子写 → `fail2ban-client -t` 校验 → 失败恢复备份（SEC_007）→ 重启 `fail2ban.service` → 失败恢复备份并尽力重启原配置（SEC_008）→ 状态确认；不编辑 `/etc/fail2ban/jail.conf`、`jail.local` 与其他 jail 文件；不做自定义 filter/jail；写操作须 `confirmDanger=true`；写互斥 SEC_003；未安装 SEC_018 | PRD FR-07 / ⚠️A6；D1 AA 附录D.3 |
| D-11 | **封禁列表与解封**：`ban/list` 解析 `fail2ban-client status sshd`（sshd 封禁 IP 列表）+ `fail2ban-client status`（全部 jail 只读概览）；解封仅限 sshd jail，IP 必须为合法 IPv4/IPv6 字面量（否则 SEC_001 fields）且当前在 sshd 封禁列表（否则 SEC_021），`fail2ban-client set sshd unbanip <ip>`（参数数组）；解封须 `confirmDanger=true`；不提供手动加封、不解封其他 jail；未安装/未运行 → 读接口以 `installed`/`running` 标志如实返回（不伪造空列表正常），写接口 SEC_018/SEC_019；命令执行/解析失败 SEC_020 | PRD FR-08 / ⚠️A6；D1 AA 附录D.3 |
| D-12 | **系统用户与密码**：只读可列出全部用户（`locked`/`passwordSet`/`emptyPassword` 仅由 `/etc/shadow` 派生布尔，**不返回口令哈希**；shadow 不可读 → 字段 `null` + `shadowAvailable=false`）；写操作仅普通登录用户（UID 1000~65533），root（UID 0）与系统账号（UID 1~999、65534）受保护（SEC_024）；创建：用户名 `^[a-z_][a-z0-9_-]{0,31}$`、默认建家目录、shell 必须 ∈ `/etc/shells`（否则 SEC_026）、主组默认同名用户组或已有非系统组、附加组限非系统组（≤16）；删除默认保留家目录，`removeHome=true` 须 `confirmRemoveHome=true`（否则 SEC_004 needRemoveHomeConfirm）；锁定/解锁 `usermod -L` / `-U`（已满足 → `changed=false` 幂等不记审计）；密码重置 `chpasswd` 标准输入（8~128 字符、不含 `\r\n`/NUL、非全空白；不回显、不落日志/审计/库/前端存储；失败 SEC_031 不含密码）；不强制断开已有登录会话；全部写操作须 `confirmDanger=true` + 写互斥；删除用户不自动删除 sudo 授权项与公钥文件 | PRD FR-10~12 / ⚠️A8/A12；D1 AA 附录D.4 |
| D-13 | **用户组与 sudoers.d**：用户组写操作仅 GID ≥ 1000 非系统组（SEC_028）；组名 `^[a-z_][a-z0-9_-]{0,31}$`；删除要求无成员且非任何用户主组（SEC_030）；成员增删限普通登录用户与非系统组（组为主组 → SEC_030 reason=primary_group）；`/etc/sudoers.d` 列表全量只读展示（文件 ≤64 KiB；symlink 跳过/不可读如实；`managed` = 首行精确 `# dougong: managed sudoers`）；写操作仅面板管理文件（`dougong-user-<name>` / `dougong-group-<name>`，principal 名须匹配 `^[a-z][a-z0-9_-]{0,31}$`；外部文件 SEC_032、目标不存在 SEC_033）；结构化授权 `{principalType: user/group, principal, commands: "ALL" 或绝对路径命令数组 1~16 条（`^[A-Za-z0-9_./+@:=-]+$`），nopasswd}`；渲染首行 `# dougong: managed sudoers` + `<principal> ALL=(ALL) [NOPASSWD: ]<commands>`（group 前缀 `%`）；写回链：备份 `security-backup/sudoers/`（保留 20 份）→ 临时文件 0600 → `visudo -cf <临时文件>` → 原子替换 → `visudo -c` 全量校验 → 失败恢复备份并尽力重校验（SEC_007；恢复失败 SEC_010）；删除同样备份 + 全量校验失败恢复；不编辑 `/etc/sudoers` 主文件；写操作须 `confirmDanger=true` + 写互斥 | PRD FR-13/14 / ⚠️A9；D1 AA 附录D.4 |
| D-14 | **安全基线巡检与一键修复**：12 项实时只读扫描（§4.5.1 清单：empty_password / uid_zero_extra / root_ssh_login / password_auth_enabled / permit_empty_passwords / max_auth_tries / ssh_port / open_ports_firewall / security_updates / selinux_apparmor / fail2ban_status / authorized_keys_permission）；每项状态 `security_check_status`（pass / info / risk / unknown）、证据、建议、`fixable`、`fixAction`；不落库、不缓存、不定时、无历史；依赖缺失/单依赖超时 5s → 对应项 `unknown` + reason（或按清单映射），整体超时上限 30s；`check/fix` 请求项须均为当前可修复集合（5 类：root_ssh_login → PermitRootLogin prohibit-password、password_auth_enabled → PasswordAuthentication no、permit_empty_passwords → PermitEmptyPasswords no、fail2ban_status（已安装且 sshd jail 未启用）→ 启用 sshd jail 并按需 StartUnit、authorized_keys_permission → 修正 700/600/属主）；逐项复用对应写回管线（FR-04 / FR-05 / FR-07），单项失败不阻断其他项；完成后自动复扫并随响应返回最新 `scan`；不可修复/未知项 SEC_035；需强确认 SEC_004；结果枚举 `security_check_fix_result`（succeeded / failed / skipped / manual） | PRD FR-15/16 / ⚠️A10/A18；D1 AA 附录D.5；巡检只读不改系统 |
| D-15 | **系统安全更新**：包管理器经 B.5 通道探测（apt / dnf；yum 回退按通道探测）；安全更新口径：apt 候选版本来源套件名以 `-security` 结尾或 Origin 为 `Debian-Security` / Ubuntu 安全源；dnf 使用 `check-update --security` 结果（通道返回 security 标记或原始来源字段由本域判定，D3 以通道 `ListUpgradable` 返回 `isSecurity`/`source` 为准，见 §3.6）；`update/list` 只读本机索引不联网、不缓存（每次实时查询）；`update/refresh` 仅管理员显式调用（`RefreshIndex`：apt-get update / dnf makecache；用户主动联网 R-09 例外），成功后重新查询并写审计 `security_update_index_refreshed`（失败 SEC_038）；`update/install` 服务端重新查询安全更新列表为权威基准，校验包名（白名单 + 属于当前列表；否则 SEC_040），强确认（缺失 SEC_004，data.risks 提示不可自动回滚/可能影响运行中服务/不自动重启），提交 `security_update_install` 任务（互斥 SEC_041）；不自动重启系统或服务；任务结果 `result.rebootRequired` 由 `/var/run/reboot-required` 存在或 `dnf needs-restarting -r` 退出码 1 判定（尽力而为，工具缺失为 false 并附 note）；无可安装安全更新 SEC_039；通道/查询失败 SEC_036/037 | PRD FR-17/18 / ⚠️A11/A13；D1 AA 附录D.6；R-09 用户主动例外 |
| D-16 | **错误码 SEC_ 族**：本模块新增 44 个错误码 `SEC_001~044`（§3.4 表；全局唯一——已核对 `backend/internal/errcode`、既有 API 文档与全工作区无 `SEC_` 前缀占用）；鉴权/CSRF/越界复用 `AUTH_001/002/003/008`；访问频次超限复用 `RATE_LIMITED`（panel-core，HTTP 429）；字段级校验统一 SEC_001（`data.fields` 定位字段，`data.reason` 可附原因）；执行期失败写入 `task.error` 文本（SEC_043/044） | G1-03 / backend-02 §2 项目符号码先例（MIG_/ENV_/APP_）；D2 全模块错误码表最终定稿 |
| D-17 | **权限键与菜单登记**：新增权限键 `security.view`（view，查看类，非保留，无蕴含）与 `security.manage`（manage，非保留，蕴含 `security.view`）；**权限目录 40→42 键（view 16→17 / manage 15→16 / sensitive 9 不变；内置 readonly 16→17 查看键）**；读接口 `RequirePerm(security.view)`、写接口 `RequirePerm(security.manage)` + CSRF；菜单项 `{Key:"security", Permission:"security.view", Title:"服务器安全", Path:"/security", Icon:"shield"（D4 定稿；`MainLayout.vue` 已有 `shield: ShieldCheckmarkOutline` 映射）, Order:710, Visibility:[admin, readonly]}`；**B.1（account-auth 权限目录 40→42 与审计字典）与 B.2（panel-core 菜单登记与路由）已同步**（api-account-auth.md v2.14 / api-panel-core.md v3.10，2026-12-26）；路由 `/security` 位于 requiresAuth 布局下、`permission: 'security.view'` | PRD 第三部分 / D1 AA 附录B.2；权限键命名沿 firewall.view / env.view 先例；快捷键名不冲突（已核对 permissions.go 40 键） |
| D-18 | **审计动作码（23 码，非枚举池条目，category=change）**：`sshd_config_updated`、`ssh_key_added`、`ssh_key_deleted`、`ssh_key_permission_fixed`、`fail2ban_jail_updated`、`fail2ban_service_changed`、`fail2ban_ban_removed`、`system_user_created`、`system_user_deleted`、`system_user_locked`、`system_user_unlocked`、`system_user_password_reset`、`system_group_created`、`system_group_deleted`、`system_group_member_added`、`system_group_member_removed`、`sudo_grant_created`、`sudo_grant_updated`、`sudo_grant_deleted`、`security_check_fixed`、`security_update_index_refreshed`、`security_task_created`、`security_task_finished`；object_type 见 §3.4（11 种）；detail 脱敏不含口令/密码/公钥原文/私钥；查看类与只读扫描不写审计；幂等无变更不写审计；越界拒绝不记审计；**已同步入 api-account-auth.md v2.14 §3.4 审计字典（B.1，259→282）** | R-03 / PRD 第五部分；D1 AA 附录D.7 建议清单定稿 |
| D-19 | **混合模式声明（MIXED）**：统一支持自管+托管、由权限管控区分、不在表结构体现 `manage_mode`；**本模块全部对象为自管**（security_task 由面板动作独占写入；系统账号/配置/软件包实况为只读探测源不构成托管数据），不设 `manage_mode` 字段；`security.view` / `security.manage` 区分查看与变更 | 分册 Step 2；domain-model v1.40；权限模型见 §3.3 |
| D-20 | **DTO 可空、脱敏与时间纪律**：空串 DB 字段在 DTO 输出 `null`（`error`/`finishedAt`/`startedAt`/`previousValue` 等）；可空字段显式 `\|null`；时间 RFC3339 UTC；`outputTail` 为 `\n` 连接字符串（≤200 行 / ≤16 KiB 尾部，脱敏）；`message` 人读可操作；**任何响应/日志/审计 detail/任务输出不含 `/etc/shadow` 哈希、私钥、公钥 base64 原文、密码明文**；用户列表口令状态仅派生布尔；SSH 公钥列表仅类型/指纹/注释 | R-03 / I-02 / PRD N3；domain-model 不变量 I-06/I-16；前端逐形状对齐 |
| D-21 | **前端调用契约**：前端统一经 `frontend/src/api/security.ts`（`frontend/src/api/http.ts` `request` 唯一 fetch 出口）调用本模块 41 接口；页面 `frontend/src/views/security/` 不直接 fetch；DTO 类型在 `frontend/src/types/security.ts` 逐字段对齐（可空显式 `\| null`）；枚举映射在 `frontend/src/types/security.ts`（或 `frontend/src/enums/security.ts`）；错误处理=全局 http.ts 处理 `AUTH_001/002/003/008` 与 `RATE_LIMITED`，页面按 `server-security-frontend-contract.md` §6 错误处理表处理 SEC_ 码；强确认两步：首次不带 `confirmDanger` 调用 → 捕获 SEC_004 读取 `data.risks` 展示弹层 → 用户确认后带 `confirmDanger:true` 重试；任务在途时对 `task/detail` 轮询（建议 2s，终态停止）；只读视角不渲染写入口（负空间）；**完整 TS 类型、函数清单、页面数据绑定与错误处理见 `server-security-frontend-contract.md`**（本文件 §3.5 给出函数清单摘要） | PRD FR-01~18；沿用 frontend/src/api/http.ts 统一请求出口与 ApiError 机制 |
| D-22 | **编译期常量与零配置项**：本模块不新增配置键（不改 panel_config 与配置文件）；全部阈值/路径/短语为编译期常量（§3.4 业务常量表）：`SECURITY_BACKUP_ROOT="security-backup"` / `SECURITY_BACKUP_KEEP=20` / `SECURITY_SSH_DROPIN_DIR="/etc/ssh/sshd_config.d"` / `SECURITY_SSH_DROPIN_FILE="00-dougong.conf"` / `SECURITY_SSH_MAIN_CONFIG="/etc/ssh/sshd_config"` / `SECURITY_SSH_MANAGED_BEGIN/END` / `SECURITY_SSH_RAW_MAX_FILE_BYTES=131072` / `SECURITY_SSH_RAW_MAX_TOTAL_BYTES=262144` / `SECURITY_AUTHORIZED_KEYS_MAX_BYTES=1048576` / `SECURITY_FAIL2BAN_JAIL_FILE="/etc/fail2ban/jail.d/99-dougong-sshd.local"` / `SECURITY_FAIL2BAN_LOG_FILE="/var/log/fail2ban.log"` / `SECURITY_FAIL2BAN_LOG_MAX_LINES=200` / `SECURITY_FAIL2BAN_LOG_MAX_READ_BYTES=2097152` / `SECURITY_SUDOERS_DIR="/etc/sudoers.d"` / `SECURITY_SUDOERS_MANAGED_MARKER="# dougong: managed sudoers"` / `SECURITY_SUDOERS_MAX_FILE_BYTES=65536` / `SECURITY_SUDOERS_MAX_COMMANDS=16` / `SECURITY_TASK_OUTPUT_TAIL_LINES=200` / `SECURITY_TASK_OUTPUT_TAIL_MAX_BYTES=16384` / `SECURITY_INSTALL_TIMEOUT=600s` / `SECURITY_CMD_TIMEOUT=10s` / `SECURITY_SCAN_TOTAL_TIMEOUT=30s` / `SECURITY_SCAN_ITEM_TIMEOUT=5s` / `SECURITY_CHECK_FIXABLE_IDS`（5 项）/ `SECURITY_CHECK_IDS`（12 项）/ `SECURITY_MAX_UPDATE_PACKAGES=200` / `SECURITY_LIST_PAGE_SIZE_DEFAULT=20` / `SECURITY_LIST_PAGE_SIZE_MAX=100` 等 | PRD FR-01~18 / ⚠️A2~A13；常量随面板版本分发、非用户可配；无新增配置键 |
| D-23 | **跨模块 OHS 契约（B.1~B.5 已同步）**：本模块消费的 5 项契约（§3.6）已于 2026-12-26 在提供方 API 文档同步登记（B.1 account-auth 权限键 40→42 与审计字典；B.2 panel-core 菜单/路由挂载；B.3 firewall 只读端口放行查询 OHS；B.4 service-mgmt `SysdGateway` 复用 + 新增 `ReloadUnit` + `JournalGateway`；B.5 env-mgmt 系统包通道 OHS `SystemPackageGateway`）；全部为进程内调用（非 HTTP、非 MQ），main 装配注入；Go 包依赖方向为单向 server-security → 提供方（提供方不 import server-security）；调用失败如实返回、不虚构成功 | D1 AA 附录B.2 / D2 PRD 4.8 / §3.6；提供方 API 文档登记（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15） |
| D-24 | **无 CLI / 无导出 / 无新增配置**：不提供 CLI 子命令（⚠️A17）；不提供任何文件导出/下载接口（T5 N/A）；不新增配置键与 panel_config 字段；不新增表（除 `security_task`）；不改动既有模块接口 | PRD 第二部分 OUT / 第七部分 / ⚠️A17；最小接入面 |
| D-25 | **平台不支持与降级统一口径**：非 Linux / 无 systemd → 触达本机系统/命令的接口统一返回 `SEC_002 UNSUPPORTED_PLATFORM`（data.reason）；`task/list`、`task/detail` 仅读 SQLite 台账不受平台限制；sshd 未安装（SEC_013 / status 字段 `installed:false`）、fail2ban 未安装/未运行（SEC_018/019 或读接口标志）、shadow 不可读（字段 null + `shadowAvailable:false`）、firewall 无后端 / journal 不可读 / 安全更新查询失败等依赖不可用均如实降级（`unknown` / 标志 / 原因），不伪造空列表或通过结论 | PRD FR-03/09/10/15/17 / ⚠️A1/A18；D1 AA 附录D.5 扫描纪律；N1 降级如实 |
| D-26 | **失败回滚如实与写操作互斥**：所有配置写回（SSH / fail2ban jail / sudoers / authorized_keys）统一「备份 → 临时原子写 → 校验 → 失败回滚 → reload/复核」；备份失败不写入（SEC_005）；校验失败/重载失败/生效不一致自动回滚并如实返回错误（SEC_007/008/009），回滚失败返回 SEC_010 提示人工介入；写操作按作用域互斥（`ssh` 配置写 / `ssh-key` 写 / `fail2ban` / `sudoers` / 用户组账号写 / 巡检修复共用对应域锁）→ SEC_003（data.scope）；读操作可并发；后台 worker 不与 HTTP 请求上下文绑定 | PRD 第五部分本域推导 / ⚠️A3/A6/A9/A16；D1 AA 附录D.7 |
| D-27 | **跨模块契约与提供方字段以提供方同步条款为准（已同步）**：§3.6 给出 `FirewallAllowanceGateway`、`SysdGateway.ReloadUnit`、`SystemPackageGateway` 的方法签名与语义，均已于 2026-12-26 在提供方 API 文档登记（提供方文档条款为最终权威）；本模块内部以注入接口隔离（测试替身可伪化全部系统命令与 OHS） | D1 AA 附录B.2 / D2 PRD 4.8 / ⚠️A14；Go 注入面可测试（沿既有 adapter 注入先例） |

### 1.4 领域对象总览

| 聚合根 | 域内对象/值对象 | 子流程 | 关联领域对象 |
|--------|----------------|--------|-------------|
| **security_task**（安全变更任务，聚合根；表 `security_task`，迁移 050；状态机 `security_task_status` 四态） | 安全任务包结果（域内对象-实体，内嵌 `result.packages[]` JSON）；包清单 `package_names`（内嵌 JSON 数组）；输出尾部 `output_tail`（聚合字段）；任务结果摘要 `result`（内嵌 JSON 对象：`packages[]` + 计数 + `rebootRequired`） | 无（任务四态机为聚合根本体；`fail2ban 安装` 与 `安全更新安装` 为同一聚合上的两种 action，共用状态机与全机互斥） | 无（不持他域聚合根 ID；`requested_by` 为操作者名称快照；跨模块 OHS 消费见 §3.6/§4.5） |

**投影实体（不落库，零台账）**：ssh_security_item（SSH 安全项，受管 12 键）、ssh_authorized_key（SSH 公钥条目，用户 + 指纹标识）、fail2ban_jail（fail2ban jail，jail 名标识；sshd 参数受管可写）、fail2ban_ban（fail2ban 封禁条目，jail + IP 标识）、system_user（Linux 系统用户，uid 标识；含派生布尔；不含口令哈希）、system_group（Linux 系统用户组，gid 标识）、sudoers_grant（sudo 授权项，文件名标识）、security_check_item（安全基线巡检项，12 项标识）、security_update_item（安全更新包条目，包名标识）。

**功能类型判定（分册 Step 1）**：有聚合根 `security_task`、由本模块管理且有写操作、状态为**流程流转**（任务执行四态机，非数据生命周期）→ **台账混合型 + 集成对接型**（安全变更任务台账 + 大量系统实况只读投影 + 本机命令/文件写回管线 + 多提供方 OHS 集成）。据此裁剪：单聚合根 → 第 2 章仅作单聚合说明（无跨聚合设计）；混合模式按 D-19 全自管声明；第 4 章按聚合根 + 五组投影对象/动作链路展开；第 5 章必填（有 DDL）。

### 1.5 上下文映射

| 上下文 | 关系 | 机制 |
|--------|------|------|
| account-auth | 遵奉者 + OHS 消费 | 全部面板接口位于 Cookie 会话后（AuthRequired）；写接口 CSRF（CsrfGuard）；权限键 `security.view` / `security.manage`（RequirePerm；**B.1 已同步**：api-account-auth.md v2.14 权限目录 40→42、readonly 16→17、审计字典 +23 码）；审计写入 `AuditService.Record`（R-03，同事务/终态事务，脱敏） |
| panel-core | 框架 + 菜单/路由承载 | 路由组挂载 `/security`；菜单登记（Key `security` / Permission `security.view` / Title 服务器安全 / Path `/security` / Icon `shield` / Order 710；**B.2 已同步**（api-panel-core.md v3.10））；面板监听端口经 `internal/config` 进程内只读直读（SSH 端口冲突校验）；全部接口位于 panel-core 全局链（EntryPathGuard → HostGuard → RateLimit）之后，超限 `RATE_LIMITED`；本模块不定义限流码 |
| firewall | OHS 消费（B.3 已同步） | 只读 `FirewallAllowanceGateway`（§3.6）：按端口/协议查询当前后端放行状态与匹配规则摘要 + 监听端口与放行对照（复用 firewall S-43-02 口径）；用于 SSH 改端口防锁死检查与巡检 `open_ports_firewall` 项；**不新增/修改防火墙规则** |
| service-mgmt | 共享适配层（B.4 已同步） | `SysdGateway` 复用（GetUnit / StartUnit / StopUnit / RestartUnit / EnableUnit / DisableUnit）+ **新增 `ReloadUnit(ctx, name)`**（sshd reload 优先与回退 restart）；`JournalGateway.Read` 作为 fail2ban 日志回退（unit=`fail2ban.service`）；进程内适配器共享，非模块调用；系统服务清单治理仍归 service-mgmt |
| env-mgmt | OHS 消费（B.5 已同步） | 进程内 `SystemPackageGateway`（§3.6）：`DetectSystemChannel` / `RefreshIndex` / `ListUpgradable` / `InstallSystemPackages` / `QueryInstalled`；用于 fail2ban 安装、安全更新检查与刷新索引、安全更新安装（经 task worker 后台执行）；不做环境台账变更、不新增 env_type；安全更新口径与任务台账归本域 |
| terminal / file-manager | 共享实况读取口径（非契约） | 系统用户/组实况按系统账号文件直读（复用 `internal/adapter/sysuser` 口径并扩展 group/shadow 派生）；不通过 HTTP 跨模块自行调用；不改 terminal / file-manager 行为 |
| help（后续） | 备注项 | 后续帮助文档增补服务器安全功能手册与 `SEC_` 错误码释义；本轮不修改 help 产物 |
| 本机系统组件 | 数据源 + 动作通道 | sshd / fail2ban / useradd·usermod·userdel·groupadd·groupdel·gpasswd·chpasswd / visudo / ssh-keygen / systemd / journal / apt·dnf / SELinux·AppArmor / 白名单文件与 `/etc/passwd`·`/etc/group`·`/etc/shadow`·`/etc/shells`·`/etc/sudoers.d`；外部命令参数数组（R-08）；唯一联网=管理员显式刷新软件源索引（经 env-mgmt 通道，R-09 用户主动例外） |

## 2. 跨聚合根设计

本模块仅 **1 个聚合根** `security_task`，无跨聚合根不变量与跨聚合根编排（第 2 章按裁剪说明）。

聚合内对象关系：

```
security_task（聚合根，表 security_task，迁移 050）
  ├── package_names（内嵌 JSON 字符串数组）：任务目标包清单（fail2ban_install → ["fail2ban"]；security_update_install → 选中安全更新包名）
  ├── result（内嵌 JSON 对象）：{ packages: SecurityTaskPackageResult[], succeededCount, failedCount, rebootRequired, rebootNote? }
  │     └── packages[]（域内对象-实体 安全任务包结果）：{ name, currentVersion|null, targetVersion|null, result: security_task_package_result, error|null }
  ├── output_tail（聚合字段）：执行输出尾部（≤200 行/≤16 KiB，脱敏，终态定格）
  └── error（聚合字段）：失败原因文本（SEC_043/044 固定消息或「面板重启中断」，终态定格）
```

跨任务约束（同一聚合内，非跨聚合）：全机同一时刻至多一个 `pending` / `running` 任务（`idx_security_task_inflight` 部分唯一表达式索引 + 创建事务内判定）——任务创建入口仅 `POST /security/fail2ban/install`（fail2ban_install）与 `POST /security/update/install`（security_update_install）。

## 3. 应用/基础设施层设计

### 3.1 接口规范

| 项 | 规范 |
|----|------|
| 路径格式 | `/security/{resource}/{action}` 三段式（D-01）；资源段：`task` / `ssh` / `ssh-key` / `fail2ban` / `jail` / `ban` / `user` / `group` / `sudo` / `check` / `update`；动作段见 §5.1 清单 |
| HTTP 方法 | 读=GET（15 个：task/list、task/detail、ssh/status、ssh/config、ssh-key/list、fail2ban/status、fail2ban/logs、jail/get、ban/list、user/list、user/detail、group/list、sudo/list、check/scan、update/list）；写=POST（26 个：ssh/update、ssh-key/add、ssh-key/delete、ssh-key/fix-permissions、fail2ban/install、fail2ban/start、fail2ban/stop、fail2ban/restart、fail2ban/enable、fail2ban/disable、jail/update、ban/unban、user/create、user/delete、user/lock、user/unlock、user/reset-password、group/create、group/delete、group/add-member、group/remove-member、sudo/save、sudo/delete、check/fix、update/refresh、update/install） |
| 响应格式 | `{"code": 0, "message": "ok", "data": {...}}`（D-02）；HTTP 状态恒 200（成功与业务失败均如此）；失败 `code` 为符号串（`SEC_xxx` / `AUTH_xxx` / `RATE_LIMITED`），`message` 可操作提示，`data` 可带 `fields` / `risks` / `reason` / `items` / `taskId` 等载荷；字段级校验失败 `data.fields` 为 `[{field, message}]` |
| 时间格式 | RFC3339 UTC（`2026-12-26T08:00:00Z`） |
| 认证 | 复用 account-auth HttpOnly Cookie `dg_session`（AuthRequired） |
| CSRF | 全部 POST 须带 `X-CSRF-Token`（CsrfGuard）；GET 豁免 |
| 中间件链 | panel-core 全局链（EntryPathGuard → HostGuard → RateLimit）→ AuthRequired → CsrfGuard（POST）→ RequirePerm（读 `security.view`；写 `security.manage`，§3.3 矩阵）；请求体绑定失败 → SEC_001（`data.fields`） |
| 强确认约定 | 所有写接口均接受 `confirmDanger?: boolean`；服务端对每个写接口按风险定义强制校验（缺失/false → SEC_004 CONFIRM_REQUIRED，`data.risks:[{code,message}]` 供前端展示确认弹层；可附 `data.needNoKeysAck=true` / `data.needRemoveHomeConfirm=true`）；前端采用两步：不带 `confirmDanger` 首次调用捕获 SEC_004 → 展示 risks → 用户确认后带 `confirmDanger:true` 重试；硬拒绝（SEC_011/012/024 等）不可由确认绕过 |
| 用户类型标注 | 读接口：admin + readonly（权限键 `security.view`，ADR-018 全可看，敏感字段脱敏）；写接口：admin（权限键 `security.manage`；readonly 无界面入口 + 越界 AUTH_008）；无访客面 |
| 分页/筛选 | 分页请求 `page`（1 起，默认 1）/`pageSize`（默认 20，1~100，越界 SEC_001）；分页响应 `{items, total, page, pageSize}`；筛选 query 参数 camelCase 且可选；非法枚举/筛选值 → SEC_001 fields |
| DTO 可空纪律 | 可空字段一律显式 `\|null` 下发（后端 `*T` 无 omitempty），前端类型逐形状对齐；空串 DB 字段在 DTO 输出 `null`；未携带=null 语义的字段不出现（D-20） |
| 超时/限制 | 单命令超时 `SECURITY_CMD_TIMEOUT=10s`；任务安装步骤 `SECURITY_INSTALL_TIMEOUT=600s`；巡检整体 `SECURITY_SCAN_TOTAL_TIMEOUT=30s` / 单项 `SECURITY_SCAN_ITEM_TIMEOUT=5s`；SSH 原文单文件 `131072` 字节 / 总量 `262144` 字节；authorized_keys `1048576` 字节；sudoers 单文件 `65536` 字节；日志尾部 `200` 行（读取上限 `2097152` 字节）；任务输出尾部 `200` 行 / `16384` 字节；安全更新单次 `200` 包；请求体默认上限 `65536` 字节（公钥添加 ≤4096 字符）；列表分页上限 100（D-22） |

### 3.2 依赖与约束

| 依赖 | 类型 | 约束 |
|------|------|------|
| account-auth 中间件 + AuditService.Record | 框架 + OHS | AuthRequired / CsrfGuard / RequirePerm（`security.view` / `security.manage`；B.1 已同步：api-account-auth.md v2.14 权限目录 40→42、readonly 16→17、审计字典 +23 码）；不得自建会话解析；审计 R-03 同事务脱敏（detail 不含口令/密码/公钥原文/私钥） |
| panel-core | 框架 | 路由组挂载 `/security`；菜单登记（`security` / `/security` / Permission `security.view` / Order 710 / Icon `shield`；B.2 已同步〔api-panel-core.md v3.10〕）；全局访问频次管控（超限 HTTP 429 + `RATE_LIMITED`，本模块不定义限流码）；面板监听端口只读（`internal/config`，端口冲突校验） |
| firewall（B.3 已同步） | OHS（进程内，只读） | `FirewallAllowanceGateway`：端口放行状态查询 + 监听端口与放行对照（§3.6）；签名以提供方文档条款为权威；不新增/修改规则写入 |
| service-mgmt `SysdGateway` / `JournalGateway`（B.4 已同步） | 共享适配层 + 扩展 | `SysdGateway` 复用 GetUnit/StartUnit/StopUnit/RestartUnit/EnableUnit/DisableUnit + **新增 `ReloadUnit(ctx, name)`**（sshd reload 优先与回退 restart；其他模块 graceful reload 可复用）；`JournalGateway.Read` 作为 fail2ban 日志回退；系统服务清单治理仍归 service-mgmt；命令参数数组 R-08 |
| env-mgmt `SystemPackageGateway`（B.5 已同步） | OHS（进程内） | `DetectSystemChannel` / `RefreshIndex` / `ListUpgradable` / `InstallSystemPackages` / `QueryInstalled`（§3.6）；用于 fail2ban 安装、安全更新检查与刷新索引、安全更新安装（经 task worker 后台执行）；不做环境台账变更、不新增 env_type；安全更新口径与任务台账归本域 |
| SQLite | 存储 | 单表 `security_task`（迁移 050，§5.3）；单连接写串行 + 部分唯一索引承载全机单在途任务互斥；事务边界见 §4.1.1 |
| 本机系统组件 | 数据源 + 动作通道 | sshd / fail2ban / 系统账号文件 / sudoers / systemd / journal / apt·dnf / SELinux·AppArmor；白名单路径 + EvalSymlinks；外部命令参数数组（R-08）；零外部网络（除管理员显式刷新软件源索引经 env-mgmt 通道）；全部注入面可测试（D-27） |

### 3.3 权限模型

角色：admin / readonly（`panel_role` 固定枚举）；自定义角色按权限键判定；访客无面板可达面。新增权限键：`security.view`（view，非保留，无蕴含）、`security.manage`（manage，非保留，蕴含 `security.view`）；**权限目录 40→42 键（view 16→17 / manage 15→16 / sensitive 9 不变；内置 readonly 16→17 查看键）；B.1 已同步（api-account-auth.md v2.14 §C/§D/§3.4：权限目录 42 键、readonly 17 查看键、审计字典 259→282）；代码阶段同步 `internal/service/auth/permissions.go` 与角色计数测试（42 键 / readonly 17 键）**。菜单权限过滤依赖 B.2（api-panel-core.md v3.10 菜单登记，Permission `security.view`、Icon `shield`；已同步）。

**接口权限矩阵（41 接口：读 15 GET + 写 26 POST）**：

| 接口 | 方法 | admin | readonly | CSRF | 权限键 | 对应 FR |
|------|------|-------|----------|------|--------|---------|
| /security/task/list | GET | ✓ | ✓（ADR-018） | — | security.view | FR-02 |
| /security/task/detail | GET | ✓ | ✓（同上） | — | security.view | FR-02 |
| /security/ssh/status | GET | ✓ | ✓ | — | security.view | FR-03 |
| /security/ssh/config | GET | ✓ | ✓ | — | security.view | FR-03 |
| /security/ssh-key/list | GET | ✓ | ✓（仅类型/指纹/注释） | — | security.view | FR-05 |
| /security/fail2ban/status | GET | ✓ | ✓ | — | security.view | FR-09 |
| /security/fail2ban/logs | GET | ✓ | ✓ | — | security.view | FR-09 |
| /security/jail/get | GET | ✓ | ✓ | — | security.view | FR-07 |
| /security/ban/list | GET | ✓ | ✓ | — | security.view | FR-08 |
| /security/user/list | GET | ✓ | ✓（脱敏） | — | security.view | FR-10 |
| /security/user/detail | GET | ✓ | ✓（脱敏） | — | security.view | FR-10 |
| /security/group/list | GET | ✓ | ✓ | — | security.view | FR-13 |
| /security/sudo/list | GET | ✓ | ✓ | — | security.view | FR-14 |
| /security/check/scan | GET | ✓ | ✓ | — | security.view | FR-15 |
| /security/update/list | GET | ✓ | ✓ | — | security.view | FR-17 |
| /security/ssh/update | POST | ✓ | ✗（AUTH_008） | ✓ | security.manage | FR-04 |
| /security/ssh-key/add | POST | ✓ | ✗ | ✓ | security.manage | FR-05 |
| /security/ssh-key/delete | POST | ✓ | ✗ | ✓ | security.manage | FR-05 |
| /security/ssh-key/fix-permissions | POST | ✓ | ✗ | ✓ | security.manage | FR-05 |
| /security/fail2ban/install | POST | ✓ | ✗ | ✓ | security.manage | FR-06 / FR-01 |
| /security/fail2ban/start | POST | ✓ | ✗ | ✓ | security.manage | FR-06 |
| /security/fail2ban/stop | POST | ✓ | ✗ | ✓ | security.manage | FR-06 |
| /security/fail2ban/restart | POST | ✓ | ✗ | ✓ | security.manage | FR-06 |
| /security/fail2ban/enable | POST | ✓ | ✗ | ✓ | security.manage | FR-06 |
| /security/fail2ban/disable | POST | ✓ | ✗ | ✓ | security.manage | FR-06 |
| /security/jail/update | POST | ✓ | ✗ | ✓ | security.manage | FR-07 |
| /security/ban/unban | POST | ✓ | ✗ | ✓ | security.manage | FR-08 |
| /security/user/create | POST | ✓ | ✗ | ✓ | security.manage | FR-11 |
| /security/user/delete | POST | ✓ | ✗ | ✓ | security.manage | FR-11 |
| /security/user/lock | POST | ✓ | ✗ | ✓ | security.manage | FR-12 |
| /security/user/unlock | POST | ✓ | ✗ | ✓ | security.manage | FR-12 |
| /security/user/reset-password | POST | ✓ | ✗ | ✓ | security.manage | FR-12 |
| /security/group/create | POST | ✓ | ✗ | ✓ | security.manage | FR-13 |
| /security/group/delete | POST | ✓ | ✗ | ✓ | security.manage | FR-13 |
| /security/group/add-member | POST | ✓ | ✗ | ✓ | security.manage | FR-13 |
| /security/group/remove-member | POST | ✓ | ✗ | ✓ | security.manage | FR-13 |
| /security/sudo/save | POST | ✓ | ✗ | ✓ | security.manage | FR-14 |
| /security/sudo/delete | POST | ✓ | ✗ | ✓ | security.manage | FR-14 |
| /security/check/fix | POST | ✓ | ✗ | ✓ | security.manage | FR-16 |
| /security/update/refresh | POST | ✓ | ✗ | ✓ | security.manage | FR-17 |
| /security/update/install | POST | ✓ | ✗ | ✓ | security.manage | FR-18 / FR-01 |

数据权限规则：无行级隔离——系统用户列表/详情、SSH 配置与公钥列表、fail2ban 状态/日志/封禁、用户组、sudoers 摘要、巡检结果、安全更新列表、任务列表/详情两角色可见集一致（敏感字段两角色均脱敏：口令哈希/私钥/公钥原文/密码永不返回）；角色差异仅体现在 26 个写接口（admin 专属 `security.manage` + CSRF）。readonly 越界由 RequirePerm 拦截返回 `AUTH_008`（附 `data.missingPermission`）；前端只读视角不渲染写入口。自定义角色持有 `security.manage` 即获得全部写能力（`security.view` 自动蕴含）。

### 3.4 公共规范

**错误码**（SEC_ 前缀本模块新增 44 个：SEC_001~044；鉴权/CSRF/越界复用 account-auth 码族；限流复用 panel-core `RATE_LIMITED`；已核对全局唯一——`backend/internal/errcode`、既有 API 文档与全工作区无 SEC_ 前缀占用）：

| code | 标识 | HTTP 语义 | 说明（使用接口/场景） |
|------|------|----------|----------------------|
| 0 | OK | 成功 | — |
| SEC_001 | INVALID_PARAM | 参数错误 | body/query 绑定失败、必填缺失、字段校验失败（`data.fields:[{field,message}]`）、枚举/筛选值非法、分页越界、非法用户名/组名/IP/指纹/命令/文件名、`changes` 为空或含未知键、`params` 为空或含未知参数、请求项为空等；全部接口 |
| SEC_002 | UNSUPPORTED_PLATFORM | 拒绝 | 非 Linux / 无 systemd 环境不支持（除 task/list、task/detail 外全部接口；`data.reason`） |
| SEC_003 | OPERATION_IN_PROGRESS | 参数冲突 | 同一写作用域已有写操作进行中（SSH 配置 / ssh-key / fail2ban / sudoers / 账号组 / 巡检修复；`data.scope`）；全部写接口 |
| SEC_004 | CONFIRM_REQUIRED | 参数错误 | 高风险操作需强确认（`confirmDanger` 缺失/false；`data.risks:[{code,message}]` 为服务端计算的风险列表；可附 `data.needNoKeysAck:true` / `data.needRemoveHomeConfirm:true`）；全部写接口按各自风险定义 |
| SEC_005 | BACKUP_FAILED | 操作失败 | 改前备份失败（目录/权限/磁盘空间）——不写入正式文件、不重载（`data.target`）；SSH / ssh-key / jail / sudoers 写接口 |
| SEC_006 | FILE_IO_FAILED | 操作失败 | 白名单配置文件/系统账号文件读失败或写入失败（含 `sshd -T`/`sshd -t` 输出不可读、`/etc/passwd` 不可读、public key 文件过大等；`data.reason`）；相关读写接口 |
| SEC_007 | VALIDATION_FAILED_ROLLED_BACK | 操作失败 | 配置校验失败并已自动回滚（`sshd -t` / `fail2ban-client -t` / `visudo -cf` 或 `visudo -c`；`data.target` = ssh / sshd_config / fail2ban_jail / sudoers；`data.detail` 为校验器 stderr 首行脱敏摘要）；SSH / jail / sudo 写接口及 check/fix 逐项结果 |
| SEC_008 | RELOAD_FAILED_ROLLED_BACK | 操作失败 | 重载/重启失败并已自动回滚（`sshd` reload/restart 或 `fail2ban.service` 重启失败后恢复原配置；`data.target`）；SSH / jail 写接口 |
| SEC_009 | NOT_EFFECTIVE_ROLLED_BACK | 操作失败 | 生效值复核不一致并已自动回滚（`sshd -T` 生效值 ≠ 期望值，防 first-match 被抢占；`data.target:"sshd_config"`） |
| SEC_010 | ROLLBACK_FAILED | 操作失败 | 自动回滚失败（恢复备份失败或回滚后重载失败），需人工介入（`data.target` / `data.reason`）；相关写接口及 check/fix 逐项结果 |
| SEC_011 | SSH_LOCKOUT_REFUSED | 拒绝 | SSH 防锁死硬拒绝：合并生效值后 `passwordAuthentication=no` 且 `pubkeyAuthentication=no`（不受确认绕过） |
| SEC_012 | SSH_PORT_CONFLICT | 拒绝 | SSH 新端口被占用或等于面板监听端口（`data.reason` = `in_use` / `panel_port`） |
| SEC_013 | SSHD_NOT_INSTALLED | 拒绝 | sshd 未安装或服务单元 `sshd.service` / `ssh.service` 均不可用（写接口前置；`GET ssh/status` 以 `sshd.installed=false` 返回不报错） |
| SEC_014 | SSH_KEY_INVALID | 参数错误 | 公钥格式无效 / 类型不在 `ssh_key_type` / 含 options / 为证书（`data.reason` = `invalid_format` / `unsupported_type` / `options_not_allowed` / `cert_not_allowed` / `too_long`） |
| SEC_015 | SSH_KEY_DUPLICATE | 参数错误 | 目标用户 authorized_keys 已存在同 SHA256 指纹公钥（`data.fingerprint`） |
| SEC_016 | SSH_KEY_NOT_FOUND | 拒绝 | 指定指纹公钥不存在（`data.fingerprint`）；ssh-key/delete |
| SEC_017 | SSH_KEY_PATH_INVALID | 拒绝 | 公钥路径异常：`.ssh` 或 authorized_keys 为符号链接 / home 不在白名单或不可读 / 文件过大（`data.reason`）；ssh-key/* |
| SEC_018 | FAIL2BAN_NOT_INSTALLED | 拒绝 | fail2ban 未安装（jail/update、ban/unban、服务启停前置；状态/列表/日志读接口以 `installed:false` 或 unavailable 返回不报错） |
| SEC_019 | FAIL2BAN_NOT_RUNNING | 拒绝 | fail2ban 服务未运行（ban/unban 前置） |
| SEC_020 | FAIL2BAN_CMD_FAILED | 操作失败 | `fail2ban-client` 执行失败或输出解析失败（status/list/unban/jail 校验；`data.reason`） |
| SEC_021 | BAN_NOT_FOUND | 拒绝 | 解封 IP 不在 sshd jail 当前封禁列表（`data.ip`）；ban/unban |
| SEC_022 | FAIL2BAN_SERVICE_FAILED | 操作失败 | fail2ban 服务启停/重启/自启操作失败（`SysdGateway` 失败/超时；`data.action`） |
| SEC_023 | USER_NOT_FOUND | 拒绝 | 系统用户不存在（`data.user`） |
| SEC_024 | USER_PROTECTED | 拒绝 | 受保护账号或不在可管理范围：root / 系统账号（UID 1~999、65534）/ 非普通登录用户用于用户/组/公钥写操作（`data.user` / `data.reason`）；用户/组/sudo/ssh-key 接口 |
| SEC_025 | USER_EXISTS | 参数错误 | 用户名已存在（`data.username`；含同名组冲突场景）；user/create |
| SEC_026 | SHELL_INVALID | 参数错误 | 登录 shell 不在 `/etc/shells`（`data.field:"shell"`）；user/create |
| SEC_027 | GROUP_NOT_FOUND | 拒绝 | 用户组不存在（`data.group`）；group/*、user/create、sudo/save |
| SEC_028 | GROUP_PROTECTED | 拒绝 | 系统用户组（GID < 1000）受保护，不可创建/删除/改成员或作为用户主组/附加组（`data.group`）；group/*、user/create |
| SEC_029 | GROUP_EXISTS | 参数错误 | 用户组已存在或与现有用户同名冲突（`data.groupName`）；group/create |
| SEC_030 | GROUP_NOT_EMPTY | 拒绝 | 组非空或为任何用户主组（删除）；或尝试移除用户主组成员（`data.reason`: `not_empty` / `primary_group`）；group/delete、group/remove-member |
| SEC_031 | USER_OP_FAILED | 操作失败 | 系统账号/组命令执行失败（useradd / userdel / usermod / groupadd / groupdel / gpasswd / chpasswd；`data.command`、`data.reason` 脱敏摘要，绝不含密码）；user/*、group/* |
| SEC_032 | SUDO_FILE_NOT_MANAGED | 拒绝 | sudoers.d 文件非面板管理（首行非 `# dougong: managed sudoers`）不可修改/删除，或 `/etc/sudoers.d` 目录不可用（`data.fileName` / `data.reason`）；sudo/save、sudo/delete |
| SEC_033 | SUDO_FILE_NOT_FOUND | 拒绝 | sudoers.d 目标文件不存在（`data.fileName`）；sudo/delete |
| SEC_034 | SUDO_PRINCIPAL_INVALID | 参数错误 | 授权主体不存在（用户或用户组均查无）或主体名不符合文件名安全规则（`^[a-z][a-z0-9_-]{0,31}$`）（`data.field:"principal"` / `data.principalType`）；sudo/save |
| SEC_035 | CHECK_ITEM_NOT_FIXABLE | 参数错误 | 巡检修复请求项不可修复/未知/当前 fixable=false（`data.items:[{id, reason}]`）；check/fix |
| SEC_036 | PACKAGE_CHANNEL_UNAVAILABLE | 拒绝 | 系统包通道不可用或平台/包管理器不支持（`data.reason`）；fail2ban/install、update/list、update/refresh、update/install |
| SEC_037 | PACKAGE_QUERY_FAILED | 操作失败 | 包管理器查询/解析失败（`data.reason`）；update/list、update/refresh、update/install |
| SEC_038 | INDEX_REFRESH_FAILED | 操作失败 | 刷新软件源索引失败（网络/源配置/命令非零退出；`data.reason`）；update/refresh |
| SEC_039 | NO_SECURITY_UPDATES | 拒绝 | 当前没有可安装的安全更新（`all=true` 或清单为空时）；update/install |
| SEC_040 | SECURITY_UPDATE_INVALID | 参数错误 | 请求安装的包名不合法或不在当前安全更新列表（`data.fields` / `data.invalid: string[]`）；update/install |
| SEC_041 | TASK_IN_FLIGHT | 参数冲突 | 已存在在途安全任务（pending/running）——拒绝创建新任务；`data.taskId` 指向在途任务；fail2ban/install、update/install |
| SEC_042 | TASK_NOT_FOUND | 拒绝 | taskId 不存在（`data.taskId`）；task/detail |
| SEC_043 | FAIL2BAN_INSTALL_FAILED | 操作失败 | fail2ban 安装任务执行失败（写入 `task.error` 文本：`SEC_043: fail2ban 安装失败[: reason]`；非同步包络错误） |
| SEC_044 | SECURITY_UPDATE_INSTALL_FAILED | 操作失败 | 安全更新安装任务执行失败（写入 `task.error` 文本：`SEC_044: 安全更新安装失败[: reason]`；非同步包络错误） |
| AUTH_001/002/003/008 | （复用） | 401/403 | 未登录 / 会话过期 / CSRF 失败 / 权限不足（account-auth 归口；AUTH_008 附 missingPermission） |
| RATE_LIMITED | （复用） | 429 | 访问频次超限（panel-core 全局中间件；HTTP 429 + 包络；本模块不定义限流码） |

> **任务错误文本规约（D-04/D-16）**：`task.error` = `SEC_043: fail2ban 安装失败[: <reason>]` 或 `SEC_044: 安全更新安装失败[: <reason>]`；面板重启恢复 `error=「面板重启中断」`（无 SEC_ 前缀）；执行期失败码 SEC_043/044 主要经 `task.error` 与 `result.packages[].error` 呈现；同步前置/校验/写回失败以失败包络返回（SEC_001~042）。

**枚举**（全部引用枚举池 `04-business-enum.md`，M3 核对；本域 5 项 D2 定稿 + 2 项 D3 新增定稿，无内联重定义）：

| 枚举标识 | 取值 | 来源池 | 用途 |
|---------|------|--------|------|
| security_task_action | fail2ban_install \| security_update_install | 04-business-enum.md（D2 定稿） | 任务动作维度（task.action、list 筛选、审计 detail） |
| security_task_status | pending \| running \| succeeded \| failed | 04-business-enum.md（D2 定稿） | 任务四态状态机（task.status、list 筛选、互斥索引） |
| security_task_package_result | succeeded \| failed \| skipped | 04-business-enum.md（**D3 新增定稿**） | 任务逐包结果（`result.packages[].result`） |
| security_check_status | pass \| info \| risk \| unknown | 04-business-enum.md（D2 定稿） | 巡检项逐项状态（check/scan items[].status、汇总计数） |
| security_check_fix_result | succeeded \| failed \| skipped \| manual | 04-business-enum.md（**D3 新增定稿**） | 巡检一键修复逐项结果（check/fix results[].result） |
| ssh_permit_root_login | yes \| no \| prohibit-password \| forced-commands-only | 04-business-enum.md（D2 定稿） | PermitRootLogin 取值域（ssh/status 与 ssh/update changes.permitRootLogin 校验） |
| ssh_key_type | ssh-ed25519 \| ssh-rsa \| ecdsa-sha2-nistp256 \| ecdsa-sha2-nistp384 \| ecdsa-sha2-nistp521 \| sk-ssh-ed25519@openssh.com \| sk-ecdsa-sha2-nistp256@openssh.com | 04-business-enum.md（D2 定稿） | SSH 公钥类型白名单与列表 type 字段（ssh-key/list·add） |
| package_manager_family | apt \| dnf \| yum | 04-business-enum.md（既有定稿） | update/list manager 字段与安全更新口径（apt/dnf；yum 回退按通道探测） |
| panel_role | admin \| readonly | 04-business-enum.md（既有定稿） | 角色定义（权限模型 §3.3） |
| audit_action | change \| security | 04-business-enum.md（既有定稿） | 审计类别（本模块动作均 category=change） |
| audit_result | success \| failure | 04-business-enum.md（既有定稿） | 审计结果（成功→success；任务 failed→failure） |
| audit_source | web \| cli \| system | 04-business-enum.md（既有定稿） | 审计来源（本模块面板操作=web；后台任务终态/启动恢复沿任务创建来源 web） |

> 非枚举池的编译期常量取值（标注说明，不构成内联枚举池定义）：`ssh/status` 的 `managedItems[].source`（`file` / `default`）、`ssh/config` 的 `files[].role`（`main` / `dropin`）、`fail2ban/logs` 的 `source`（`file` / `journal`）、`user/list` 的 `filter`（`all` / `regular` / `system` / `locked`）、`sudo` 的 `principalType`（`user` / `group`）、`check` 的 `id`（12 项，§4.5.1）与 `fixAction`（5 项）、`status` 的 `reason` 枚举码（如 `in_use` / `panel_port` / `invalid_format` 等）——均为编译期常量（沿既有 `kind`/`step` 先例），不进入枚举池；`SECURITY_*` 业务常量见下。

**审计动作码**（23 码，非枚举池条目，category=change；`object_type` 见下；detail 脱敏不含口令/密码/公钥原文/私钥；**已同步入 api-account-auth.md v2.14 §3.4 审计字典（B.1 已同步）**）：

| 动作码 | 触发 | object_type / object_id | detail（脱敏） |
|--------|------|------------------------|----------------|
| sshd_config_updated | `POST /security/ssh/update` 保存成功且 changed=true | sshd_config / `"sshd"` | `{changedKeys:[...], appliedKeys:[...], backupFile, reloaded, risksConfirmed:boolean}`（不含 secret；值为配置项非凭据） |
| ssh_key_added | `POST /security/ssh-key/add` 成功 | ssh_authorized_key / fingerprint | `{user, type, fingerprint, comment}`（不含公钥原文） |
| ssh_key_deleted | `POST /security/ssh-key/delete` 成功 | ssh_authorized_key / fingerprint | `{user, fingerprint, comment}`（不含公钥原文） |
| ssh_key_permission_fixed | `POST /security/ssh-key/fix-permissions` 成功且 changed=true | ssh_authorized_key / user（或 `"all"`） | `{fixed:[{user, changes:[...]}]}`（仅权限/属主变更项） |
| fail2ban_jail_updated | `POST /security/jail/update` 成功且 changed=true | fail2ban_jail / `"sshd"` | `{changedKeys:[...], params:{enabled,maxretry,findtime,bantime,ignoreipCount}, backupFile, restarted:boolean}` |
| fail2ban_service_changed | `POST /security/fail2ban/{start\|stop\|restart\|enable\|disable}` 成功 | fail2ban_service / `"fail2ban.service"` | `{action, activeState, enabledState}` |
| fail2ban_ban_removed | `POST /security/ban/unban` 成功 | fail2ban_ban / `<ip>` | `{jail:"sshd", ip}` |
| system_user_created | `POST /security/user/create` 成功 | system_user / username | `{username, uid, shell, primaryGroup, groups:[...]}` |
| system_user_deleted | `POST /security/user/delete` 成功 | system_user / username | `{username, uid, removeHome}` |
| system_user_locked | `POST /security/user/lock` 成功且 changed=true | system_user / username | `{username, locked:true}` |
| system_user_unlocked | `POST /security/user/unlock` 成功且 changed=true | system_user / username | `{username, locked:false}` |
| system_user_password_reset | `POST /security/user/reset-password` 成功 | system_user / username | `{username, result:"success"}`（**绝不含密码**） |
| system_group_created | `POST /security/group/create` 成功 | system_group / groupName | `{groupName, gid}` |
| system_group_deleted | `POST /security/group/delete` 成功 | system_group / groupName | `{groupName, gid}` |
| system_group_member_added | `POST /security/group/add-member` 成功且 changed=true | system_group / groupName | `{groupName, username}` |
| system_group_member_removed | `POST /security/group/remove-member` 成功且 changed=true | system_group / groupName | `{groupName, username}` |
| sudo_grant_created | `POST /security/sudo/save` 新建成功且 changed=true | sudo_grant / fileName | `{fileName, principalType, principal, commandsAll, commands, nopasswd, backupFile}` |
| sudo_grant_updated | `POST /security/sudo/save` 更新成功且 changed=true | sudo_grant / fileName | 同 created |
| sudo_grant_deleted | `POST /security/sudo/delete` 成功 | sudo_grant / fileName | `{fileName, backupFile}` |
| security_check_fixed | `POST /security/check/fix` 受理执行后（含逐项结果，全部 skipped 也记一次） | security_check / `"batch"` | `{results:[{id, result, rolledBack}], succeededCount, failedCount, skippedCount, manualCount}` |
| security_update_index_refreshed | `POST /security/update/refresh` 成功刷新索引后 | system_package_index / `"system"` | `{manager, securityUpdateCount, otherUpgradableCount}` |
| security_task_created | `POST /security/fail2ban/install` 或 `POST /security/update/install` 创建任务同事务 | security_task / taskId | `{taskId, action, packageNames, packageCount}` |
| security_task_finished | 任务终态定格同事务（succeeded/failed 均记） | security_task / taskId | `{taskId, action, status, packageCount, succeededCount, failedCount, rebootRequired, errorCode?}` |

> 失败语义：失败的任务终态同样写 `security_task_finished`（audit_result=failure）；同步前置拒绝/校验失败/互斥/确认缺失/写回失败（已回滚）不写审计（状态未变更）；查看类与只读扫描不写审计；幂等无变更（changed=false）不写审计；写操作成功时写对应动作码（`result=success`）。审计 `source=web`（面板会话操作）；任务终态审计由 worker 以任务创建来源写入（当前仅 Web，无 CLI）。

**业务常量**（编译期常量，非枚举池条目；D-22）：

| 常量 | 值 | 说明 |
|------|-----|------|
| SECURITY_BACKUP_ROOT | `security-backup` | 写前备份根（`{面板数据目录}/security-backup/{sshd,ssh,fail2ban,sudoers}/<yyyyMMdd-HHmmss>/<原文件名>`，D-06/D-08/D-10/D-13） |
| SECURITY_BACKUP_KEEP | 20 | 每目标文件保留最近备份份数（写入时裁剪最旧） |
| SECURITY_SSH_MAIN_CONFIG | `/etc/ssh/sshd_config` | sshd 主配置（白名单） |
| SECURITY_SSH_DROPIN_DIR / SECURITY_SSH_DROPIN_FILE | `/etc/ssh/sshd_config.d` / `00-dougong.conf` | SSH drop-in 目录与受管文件（排序最前、优先写入；D-06） |
| SECURITY_SSH_MANAGED_BEGIN / END | `# BEGIN dougong managed` / `# END dougong managed` | 主配置回退受控块标记（无 Include 时；D-06） |
| SECURITY_SSH_RAW_MAX_FILE_BYTES / TOTAL | 131072 / 262144 | 配置原文单文件 / 总量读取上限（超限截断标注 truncated；D-06/§4.2） |
| SECURITY_AUTHORIZED_KEYS_MAX_BYTES | 1048576 | authorized_keys 读取上限（1 MiB；D-08） |
| SECURITY_SSH_KEY_TYPES | `ssh-ed25519`,`ssh-rsa`,`ecdsa-sha2-nistp256`,`ecdsa-sha2-nistp384`,`ecdsa-sha2-nistp521`,`sk-ssh-ed25519@openssh.com`,`sk-ecdsa-sha2-nistp256@openssh.com` | 公钥类型白名单（与枚举 ssh_key_type 一致，D-08） |
| SECURITY_SSH_MANAGED_KEYS | `port`,`permitRootLogin`,`passwordAuthentication`,`pubkeyAuthentication`,`permitEmptyPasswords`,`maxAuthTries`,`maxSessions`,`loginGraceTime`,`clientAliveInterval`,`clientAliveCountMax`,`allowUsers`,`denyUsers` | 12 受管安全项（D-06；§4.2.1） |
| SECURITY_SSH_DEFAULTS | `{port:22, permitRootLogin:"prohibit-password", passwordAuthentication:true, pubkeyAuthentication:true, permitEmptyPasswords:false, maxAuthTries:6, maxSessions:10, loginGraceTime:120, clientAliveInterval:0, clientAliveCountMax:3, allowUsers:[], denyUsers:[]}` | SSH 受管 12 键在 `sshd -T` 缺省时的默认回显（值见 §4.2.1 默认值表；与 `SECURITY_FAIL2BAN_DEFAULT_PARAMS` 同构） |
| SECURITY_FAIL2BAN_JAIL_FILE | `/etc/fail2ban/jail.d/99-dougong-sshd.local` | sshd jail 受管落点（仅 `[sshd]` 段；D-10） |
| SECURITY_FAIL2BAN_LOG_FILE | `/var/log/fail2ban.log` | 日志优先读取文件（白名单；D-09） |
| SECURITY_FAIL2BAN_LOG_MAX_LINES / MAX_READ_BYTES | 200 / 2097152 | 日志尾部最大行数 / 读尾部上限字节（D-09） |
| SECURITY_SUDOERS_DIR / MANAGED_MARKER | `/etc/sudoers.d` / `# dougong: managed sudoers` | sudoers 目录与面板管理文件首行标记（D-13） |
| SECURITY_SUDOERS_MAX_FILE_BYTES / MAX_COMMANDS | 65536 / 16 | sudoers 单文件大小上限 / 单授权命令数上限（D-13） |
| SECURITY_SUDOERS_FILE_PREFIXES | `dougong-user-` / `dougong-group-` | 面板管理文件名前缀（D-13） |
| SECURITY_TASK_OUTPUT_TAIL_LINES / MAX_BYTES | 200 / 16384 | 任务输出尾部行数 / 字节上限（保留尾部并标注截断；D-20） |
| SECURITY_INSTALL_TIMEOUT | 600s | 任务安装步骤（系统包通道调用）超时（D-05） |
| SECURITY_CMD_TIMEOUT | 10s | 单条外部命令超时（`sshd -t/-T`、`fail2ban-client`、`visudo`、`usermod`、`chpasswd` 等；D-26） |
| SECURITY_SCAN_TOTAL_TIMEOUT / ITEM_TIMEOUT | 30s / 5s | 巡检整体 / 单依赖超时（超时项 unknown；D-14） |
| SECURITY_CHECK_IDS | `empty_password`,`uid_zero_extra`,`root_ssh_login`,`password_auth_enabled`,`permit_empty_passwords`,`max_auth_tries`,`ssh_port`,`open_ports_firewall`,`security_updates`,`selinux_apparmor`,`fail2ban_status`,`authorized_keys_permission` | 12 巡检项标识（§4.5.1） |
| SECURITY_CHECK_FIXABLE_IDS | `root_ssh_login`,`password_auth_enabled`,`permit_empty_passwords`,`fail2ban_status`,`authorized_keys_permission` | 5 可一键修复项（`fail2ban_status` 仅已安装时 fixable=true；§4.5.1） |
| SECURITY_MAX_UPDATE_PACKAGES | 200 | 单次安全更新安装包数上限（超限 SEC_001/SEC_040；D-15） |
| SECURITY_LIST_PAGE_SIZE_DEFAULT / MAX | 20 / 100 | 列表分页默认 / 上限（越界 SEC_001） |
| SECURITY_USER_RESERVED_NAME | `root` | root 受保护（UID 0；D-12） |
| SECURITY_REGULAR_UID_MIN / MAX_EXCLUSIVE | 1000 / 65534 | 普通登录用户 UID 区间（1000 ≤ UID < 65534；D-12） |
| SECURITY_REGULAR_GID_MIN | 1000 | 非系统用户组 GID 下限（GID < 1000 为系统组受保护；D-13） |
| SECURITY_PASSWORD_MIN / MAX | 8 / 128 | 系统用户密码长度范围（字符数；D-12） |
| SECURITY_CHECK_ITEM_NAMES | 12 项中文名（§4.5.1 表） | 巡检项展示名（编译期常量，服务端权威下发） |
| SECURITY_FAIL2BAN_DEFAULT_PARAMS | `{enabled:false,maxretry:5,findtime:600,bantime:600,ignoreip:[]}` | 受管文件缺省时的回显默认值（D-10；实现期按 fail2ban 默认语义核对） |

**配置项**：无新增配置键（全部阈值/路径/短语为编译期常量；不改 panel_config 与配置文件）。

### 3.5 前端调用契约（摘要；完整契约见 `server-security-frontend-contract.md`）

**调用层**：唯一 fetch 出口 `frontend/src/api/http.ts` 的 `request`；新增 `frontend/src/api/security.ts` 封装 41 个接口函数（页面 `views/security/` 与组件不直接 fetch）；类型定义 `frontend/src/types/security.ts` 逐字段对齐本契约，可空字段显式 `| null`；枚举映射 `frontend/src/types/enums.ts`（7 项字典，D4 定稿）；全局 `http.ts` 拦截器负责 `AUTH_001/002/003/008` 与 `RATE_LIMITED`；页面按错误处理表处理 SEC_ 码；**完整 TS 类型、函数清单、页面数据绑定、错误处理表、只读负空间与验收清单以 `server-security-frontend-contract.md` 为准**。

**页面与路由（D4 已定稿：admin/readonly 双 PageSpec）**：路由 `/security`（侧栏菜单「服务器安全」，`permission: 'security.view'`，Icon `shield`，Order 710；单页 7 页签，固定顺序：`?tab=ssh|fail2ban|users|sudo|check|updates|tasks`，缺省 `ssh`、非法值回落 `ssh`；渲染组件与只读负空间见 `interaction/admin/server-security/server-security.md` 与 `interaction/readonly/server-security/server-security.md`）。只读用户可调 15 个读函数，26 个写函数不渲染入口（后端 `security.manage` 双保险）。强确认两步：首次不带 `confirmDanger` 调用 → 捕获 SEC_004 读取 `data.risks` 展示确认弹层 → 用户确认后带 `confirmDanger:true` 重试（`acknowledgeNoKeys` / `confirmRemoveHome` 按 `data` 标志追加）。任务在途：`task/list` 返回 `inFlightTaskId` 非空或任务 `pending`/`running` 时，对 `task/detail` 轮询（2s，`silent:true`，终态 `succeeded`/`failed` 停止并刷新列表/相关列表；连续 3 次网络失败暂停并可重试）；页面切走/卸载停止轮询。

**API 函数清单（`frontend/src/api/security.ts`；41 个，全部经 `request`）**：

| 函数 | 方法与路径 | 请求 | 响应 data | 页面用途 |
|------|-----------|------|-----------|---------|
| securityTaskList(q?) | GET /security/task/list | query `{action?, status?, page?, pageSize?}` | SecurityTaskListData | 任务记录页签列表/在途提示 |
| securityTaskDetail(taskId) | GET /security/task/detail | query `{taskId}` | SecurityTaskDetail | 任务详情（逐包结果/输出尾部/失败原因） |
| securitySshStatus() | GET /security/ssh/status | 无 | SshStatusData | SSH 页签环境与生效值 |
| securitySshConfig() | GET /security/ssh/config | 无 | SshConfigData | SSH 页签配置原文只读 |
| securitySshUpdate(body) | POST /security/ssh/update | `SshUpdateRequest` | SshUpdateResult | SSH 安全项保存（两步强确认） |
| securitySshKeyList(user?) | GET /security/ssh-key/list | query `{user?}` | SshKeyListData | SSH 公钥列表 |
| securitySshKeyAdd(body) | POST /security/ssh-key/add | `{user, publicKey, confirmDanger?}` | `{user, added:true, key, permission}` | 粘贴添加公钥 |
| securitySshKeyDelete(body) | POST /security/ssh-key/delete | `{user, fingerprint, confirmDanger?}` | `{user, deleted:true, fingerprint, remainingCount}` | 按指纹删除公钥 |
| securitySshKeyFixPermissions(body) | POST /security/ssh-key/fix-permissions | `{user?, confirmDanger?}` | `SshKeyFixResult` | 修正公钥权限 |
| securityFail2banStatus() | GET /security/fail2ban/status | 无 | Fail2banStatusData | 登录防护页签状态 |
| securityFail2banLogs(lines?) | GET /security/fail2ban/logs | query `{lines?}` | Fail2banLogData | 日志尾部展示 |
| securityFail2banInstall(body) | POST /security/fail2ban/install | `{confirmDanger?}` | `Fail2banInstallResult` | 安装 fail2ban（异步任务） |
| securityFail2banStart(body) | POST /security/fail2ban/start | `{confirmDanger?}` | `Fail2banServiceResult` | 启动服务 |
| securityFail2banStop(body) | POST /security/fail2ban/stop | `{confirmDanger?}` | `Fail2banServiceResult` | 停止服务 |
| securityFail2banRestart(body) | POST /security/fail2ban/restart | `{confirmDanger?}` | `Fail2banServiceResult` | 重启服务 |
| securityFail2banEnable(body) | POST /security/fail2ban/enable | `{confirmDanger?}` | `Fail2banServiceResult` | 开启开机自启 |
| securityFail2banDisable(body) | POST /security/fail2ban/disable | `{confirmDanger?}` | `Fail2banServiceResult` | 关闭开机自启 |
| securityJailGet() | GET /security/jail/get | 无 | JailGetData | sshd jail 参数读取 |
| securityJailUpdate(body) | POST /security/jail/update | `JailUpdateRequest` | JailUpdateResult | sshd jail 参数保存 |
| securityBanList() | GET /security/ban/list | 无 | Fail2banBanListData | 封禁列表与 jail 概览 |
| securityBanUnban(body) | POST /security/ban/unban | `{ip, confirmDanger?}` | BanUnbanResult | 解封 IP |
| securityUserList(q?) | GET /security/user/list | query `{keyword?, filter?, page?, pageSize?}` | SecurityUserListData | 系统用户列表 |
| securityUserDetail(user) | GET /security/user/detail | query `{user}` | SecurityUserDetail | 用户详情抽屉 |
| securityUserCreate(body) | POST /security/user/create | `UserCreateRequest` | `{user: SecurityUserDetail}` | 新建用户 |
| securityUserDelete(body) | POST /security/user/delete | `UserDeleteRequest` | `{username, uid, deleted:true, homeRemoved}` | 删除用户 |
| securityUserLock(body) | POST /security/user/lock | `{username, confirmDanger?}` | `{username, locked:true, changed}` | 锁定用户 |
| securityUserUnlock(body) | POST /security/user/unlock | `{username, confirmDanger?}` | `{username, locked:false, changed}` | 解锁用户 |
| securityUserResetPassword(body) | POST /security/user/reset-password | `{username, newPassword, confirmDanger?}` | `{username, passwordReset:true}` | 重置密码（不回显） |
| securityGroupList(keyword?) | GET /security/group/list | query `{keyword?}` | SecurityGroupListData | 用户组列表 |
| securityGroupCreate(body) | POST /security/group/create | `{groupName, confirmDanger?}` | `{group: SecurityGroupItem}` | 新建组 |
| securityGroupDelete(body) | POST /security/group/delete | `{groupName, confirmDanger?}` | `{groupName, deleted:true}` | 删除组 |
| securityGroupAddMember(body) | POST /security/group/add-member | `{groupName, username, confirmDanger?}` | `{groupName, username, changed}` | 添加组成员 |
| securityGroupRemoveMember(body) | POST /security/group/remove-member | `{groupName, username, confirmDanger?}` | `{groupName, username, changed}` | 移除组成员 |
| securitySudoList() | GET /security/sudo/list | 无 | SudoListData | sudo 授权列表 |
| securitySudoSave(body) | POST /security/sudo/save | `SudoSaveRequest` | `SudoSaveResult` | 新建/更新面板管理授权项 |
| securitySudoDelete(body) | POST /security/sudo/delete | `{fileName, confirmDanger?}` | `{fileName, deleted:true}` | 删除面板管理授权项 |
| securityCheckScan() | GET /security/check/scan | 无 | SecurityCheckScanData | 安全巡检扫描 |
| securityCheckFix(body) | POST /security/check/fix | `CheckFixRequest` | `CheckFixResult` | 巡检项一键修复（含复扫结果） |
| securityUpdateList() | GET /security/update/list | 无 | SecurityUpdateListData | 安全更新列表 |
| securityUpdateRefresh(body) | POST /security/update/refresh | `{confirmDanger?}` | SecurityUpdateListData | 刷新软件源索引并重新检查 |
| securityUpdateInstall(body) | POST /security/update/install | `UpdateInstallRequest` | `UpdateInstallResult` | 安装安全更新（异步任务） |

> 路由/菜单（D4 已定稿）：`/security`（menu key `security`、`Permission: security.view`、Order 710、Icon `shield`、Visibility [admin, readonly]）；前端 `router/index.ts` 新增懒加载路由 `{ path: '/security', name: 'security', component: () => import('@/views/security/index.vue'), meta: { title: '服务器安全', permission: 'security.view' } }`；`MainLayout.vue` 的 `MENU_ICONS` 已有 `shield: ShieldCheckmarkOutline` 映射（`MainLayout.vue:94`，零新增映射；D4 图标定稿 `shield`）；en-US 字典新增 `'服务器安全': 'Server Security'`（`core.ts`）与 7 页签/按钮/字典词条（新分组 `security.ts`，前端代码阶段补齐；D4 已定稿文案落点见 PageSpec §7）。B.2 已同步（api-panel-core.md v3.10 菜单登记一致）。

### 3.6 跨模块 OHS 契约（B.1~B.5 已同步〔2026-12-26 提供方 API 文档登记〕；签名以提供方文档条款为准）

> 本节登记 server-security 侧（消费方）契约，均为**进程内调用**（非 HTTP、非 MQ），main 装配注入；Go 包依赖方向为单向 server-security → 提供方（提供方不 import server-security）；**B.1~B.5 已于 2026-12-26 在提供方 API 文档同步登记（api-account-auth.md v2.14 / api-panel-core.md v3.10 / api-firewall.md v1.4 / api-service-mgmt.md v1.3 / api-env-mgmt.md v1.15）并记入各文档更新记录；代码阶段按提供方条款落实**；测试经注入接口可伪化全部系统命令与 OHS。

| 编号 | 提供方 | 契约登记（Go 风格建议签名；以提供方文档条款为准） | server-security 调用点 | 失败/降级语义 |
|------|--------|--------------------------------------------|-----------------------|--------------|
| B.1 | account-auth | 权限目录新增 `security.view`（view，非保留，无蕴含）/ `security.manage`（manage，非保留，蕴含 `security.view`）——目录 40→42（view 16→17 / manage 15→16 / sensitive 9 不变；内置 readonly 16→17）；审计动作码字典 +23 码（§3.4） | 全部接口 RequirePerm 守卫与菜单过滤（B.2）；全部写接口/任务终态写审计 | 已同步（2026-12-26）：api-account-auth.md v2.14 §C/§D/§3.4（权限目录 42 键、readonly 17 查看键、审计字典 259→282）；代码阶段：`internal/service/auth/permissions.go` 与角色计数测试（42 键 / readonly 17 键）、前端 `AUDIT_ACTION_TEXT` |
| B.2 | panel-core | 菜单登记 `{Key:"security", Permission:"security.view", Title:"服务器安全", Path:"/security", Icon:"shield"(D4 定稿), Order:710, Visibility:[admin,readonly]}`；前端路由 `/security`（`meta.permission: security.view`）；面板监听端口只读（既有 `internal/config` 读取，非新增 OHS） | 菜单/路由挂载；`POST /security/ssh/update` 的端口冲突校验读取面板监听端口 | 已同步（2026-12-26）：api-panel-core.md v3.10 增量 v3.10（ModuleMenuRegistry 菜单登记）；代码阶段：`cmd/dougong/main.go` 菜单装配、前端路由与 `MENU_ICONS`（`shield` 已有映射）；端口只读既有 |
| B.3 | firewall | `FirewallAllowanceGateway`（只读进程内 OHS）：`PortAllowStatus(ctx, ports []PortCheck) ([]PortAllowResult, error)`，其中 `PortCheck{Port uint16; Protocol string /* tcp\|udp */}`、`PortAllowResult{Port uint16; Protocol string; Allowed bool; Backend string /* ufw\|firewalld\|none */; MatchedRules []string}`；`ListenPortComparison(ctx) (FirewallPortComparison, error)` 返回监听端口与放行对照（复用 firewall S-43-02 口径：`[{Port, Protocol, Address, Process?, Allowed, Backend, RuleSummary?}]` + `BackendType` + `FirewallActive bool`；已同步：api-firewall.md v1.4，2026-12-26） | `POST /security/ssh/update` 改端口前查询新端口是否放行（risk 提示，不自动改规则）；`GET /security/check/scan` `open_ports_firewall` 项 | 只读；调用失败 → `ssh/update` 按「防火墙状态未知」作为 risk 提示需确认（不硬拒）；巡检项 `unknown` + reason，不阻断其他项；**不新增/修改防火墙规则** |
| B.4 | service-mgmt | `SysdGateway` 既有方法复用：`GetUnit(ctx, name)` / `StartUnit` / `StopUnit` / `RestartUnit` / `EnableUnit` / `DisableUnit`；**新增方法** `ReloadUnit(ctx, name string) (JobResult, error)`（systemd Manager.ReloadUnit / TryRestartUnit 语义；单元不支持 reload 时返回明确错误供调用方回退 RestartUnit；签名已与提供方 api-service-mgmt v1.3 对齐，ctx 为第一参数）；`JournalGateway.Read(ctx, unit, afterCursor string, limit int) ([]Entry, error)` 既有复用；已同步：api-service-mgmt.md v1.3，2026-12-26 | `ssh/status`（GetUnit）、`ssh/update`（ReloadUnit 优先 → 失败回退 RestartUnit → GetUnit）、`fail2ban/status`（GetUnit）、`fail2ban/{start,stop,restart,enable,disable}`（SysdGateway）、`jail/update` 重启（RestartUnit）、`fail2ban/logs` 回退（JournalGateway，unit=`fail2ban.service`） | 进程内适配器共享（非模块调用）；失败如实映射 SEC_008 / SEC_022 / 状态 null；`ReloadUnit` 不支持 → 自动回退 `RestartUnit`；系统服务清单治理仍归 service-mgmt |
| B.5 | env-mgmt | `SystemPackageGateway`（进程内 OHS）：`DetectSystemChannel() SystemChannelInfo`（`{Family string /* apt\|dnf\|yum */, Available bool, Reason string}`）；`RefreshIndex(ctx) error`（apt-get update / dnf makecache，参数数组）；`ListUpgradable(ctx) ([]UpgradablePackage, error)`，`UpgradablePackage{Name, CurrentVersion, CandidateVersion, Source, Origin string, IsSecurity bool, Summary string}`（安全更新判定所需来源字段由通道返回；`IsSecurity` 或原始 `Source`/`Origin` 字段语义已由提供方 api-env-mgmt.md v1.15 定稿，D3 以二者提供为准）；`InstallSystemPackages(ctx, names []string, onOutput func(string)) (SystemInstallResult, error)`（apt 非交互 + `--force-confdef --force-confold`；dnf `-y`；参数数组 R-08；`SystemInstallResult{Packages []SystemPackageResult, OutputTail string}`、`SystemPackageResult{Name, CurrentVersion, TargetVersion, Result /* succeeded\|failed\|skipped */, Error string}`）；`QueryInstalled(ctx, pkgName string) (installed bool, version string, err error)`；已同步：api-env-mgmt.md v1.15，2026-12-26 | `POST /security/fail2ban/install` 探测/通道可用；`GET /security/update/list`（`ListUpgradable`）；`POST /security/update/refresh`（`RefreshIndex` + `ListUpgradable`）；`POST /security/update/install` 与 `fail2ban/install` 创建任务 → task worker 调 `InstallSystemPackages`；`GET /security/fail2ban/status`/`install` 可用 `QueryInstalled`/可执行探测 | 通道不可用 → SEC_036；查询/解析失败 → SEC_037；安装失败 → 任务 failed（SEC_043/044）+ error + output_tail，不自动回滚；刷新失败 → SEC_038；不做环境台账变更、不新增 env_type；超时 600s（D-05） |

> 既有复用：account-auth 会话/CSRF/错误码；panel-core 全局链/监听端口只读；本机系统组件命令与白名单文件读写（D-22 常量）。**help 同步**为后续备注项（不阻塞）。

## 4. 聚合根与领域对象详细设计

### 4.1 security_task（聚合根，台账混合型 + 集成对接型）

#### 4.1.1 领域模型

**混合模式声明**：MIXED（全自管；无托管数据源；不设 `manage_mode` 字段；D-19）。

**表结构组合**：单表 `security_task`（迁移 050，§5.3 DDL）；`package_names` / `result` 为 TEXT JSON 列内嵌（无子表、无 FK）；`output_tail` / `error` 为聚合字段。 本聚合根**无标签池、无独立操作日志表**（变更经 account-auth 审计 `security_task_created` / `security_task_finished` 追溯；状态时间线由 `created_at` / `started_at` / `finished_at` 承载；任务台账全量保留）。

**字段清单（DB 列 → API camelCase）**：

| DB 字段 | API 字段 | 类型 | 约束 | 说明 |
|--------|---------|------|------|------|
| id | id | INTEGER | PK AUTOINCREMENT | 聚合根标识（任务号；迁移 050 起） |
| action | action | TEXT | NOT NULL CHECK in (security_task_action 两值) | 任务动作：fail2ban_install / security_update_install |
| status | status | TEXT | NOT NULL DEFAULT 'pending' CHECK in (security_task_status 四值) | 任务状态（四态机；D-04） |
| package_names | packageNames | TEXT | NOT NULL DEFAULT '[]' | 目标包清单 JSON 数组（`string[]`；fail2ban_install 固定 `["fail2ban"]`；security_update_install 为经校验的安全更新包名，≤200 且去重） |
| output_tail | outputTail | TEXT | NOT NULL DEFAULT '' | 执行输出尾部（终态定格；脱敏；≤200 行 / ≤16384 字节，保留尾部；`\n` 连接） |
| error | error | TEXT | NOT NULL DEFAULT '' | 失败原因文本（终态定格；脱敏；`SEC_043/044: 固定消息[: reason]` 或「面板重启中断」） |
| result | result | TEXT | NOT NULL DEFAULT '' | 结果摘要 JSON（`SecurityTaskResult`，见下；仅终态非空，其余空串；task/detail DTO 输出 `packageResults` 与 `rebootRequired` 由本列派生） |
| requested_by | requestedBy | TEXT | NOT NULL | 发起者用户名快照（Web 会话用户名；字符串快照非 panel_user ID 引用） |
| created_at | createdAt | DATETIME | NOT NULL | 创建时间（RFC3339 UTC） |
| updated_at | updatedAt | DATETIME | NOT NULL | 更新时间 |
| started_at | startedAt | DATETIME | NULL | 开始执行时间 |
| finished_at | finishedAt | DATETIME | NULL | 终态时间 |

**结果 JSON 形状（DB `result` 列；域内对象-实体 安全任务包结果内嵌于 `packages[]`）**：

```jsonc
// SecurityTaskResult
{
  "packages": [
    { "name": "fail2ban", "currentVersion": null, "targetVersion": null, "result": "succeeded", "error": null },
    { "name": "openssl", "currentVersion": "3.0.2-0ubuntu1.10", "targetVersion": "3.0.2-0ubuntu1.15",
      "result": "failed", "error": "dpkg: error processing package openssl (--configure)" }
  ],
  "succeededCount": 1,
  "failedCount": 1,
  "rebootRequired": false,
  "rebootNote": null
}
```

- `packages[]` 为 `SecurityTaskPackageResult`（域内对象-实体，按「任务 + 包名」域内寻址；`result` ∈ `security_task_package_result`）；`rebootRequired`：安全更新安装任务终态时由 `/var/run/reboot-required` 存在或 `dnf needs-restarting -r` 退出码 1 判定（尽力而为；工具缺失/命令失败 → `false` 并在 `rebootNote` 说明；fail2ban_install 任务恒为 `false`）；`rebootNote` 可空说明文本（≤200 字符，脱敏）。
- **派生字段（不落列；list/detail 响应）**：`packageCount` = `package_names` 长度；`succeededCount` / `failedCount` 由 `result.packages[]` 统计（未终态=0）；`rebootRequired`：未终态 `null`，终态取 `result.rebootRequired`（无 result 的失败任务 `false` 或 `null`——统一取 `boolean|null`，失败且无 result 时 `false`）。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-01 | **全机单在途任务互斥**：任意时刻 `status IN ('pending','running')` 的 `security_task` 至多 1 行（跨 action） | 部分唯一索引 `idx_security_task_inflight` + 创建事务内判定；冲突 → SEC_041（data.taskId 指向在途任务） |
| I-02 | **任务创建原子**：任务创建（pending）与 `package_names` 校验快照、互斥占用、`security_task_created` 审计同事务原子；创建即落库并返回 taskId | 事务（单连接写串行）；失败整体回滚（不占互斥） |
| I-03 | **终态定格**：`succeeded` / `failed` 为终态不可逆；终态写入与 `result` / `error` / `output_tail` / `finished_at`、`security_task_finished` 审计同事务定格，同时释放互斥 | worker 终态事务（D-04）；条件更新 `WHERE id=? AND status='running'`；非法回写拒绝 |
| I-04 | **重启恢复**：面板启动扫描 `status IN ('pending','running')` 的任务置 `failed`（`error='面板重启中断'`、`finished_at=now`、`updated_at=now`）并写 `security_task_finished`（audit_result=failure，detail errorCode=null/「interrupted」）；不自动重试 | 启动恢复（SecurityTaskRecover）；恢复过程不虚构成功 |
| I-05 | **状态机合法**：仅允许 pending→running→succeeded/failed 及重启恢复 pending/running→failed；终态不再变化 | 状态更新带 `WHERE status='pending'` / `'running'` 条件；非法变更拒绝 |
| I-06 | **输出/错误脱敏限长**：`output_tail` ≤200 行且 ≤16384 字节（保留尾部、标注截断）；`error` 为脱敏固定消息 + 原因摘要（≤512 字节）；`result` 与审计 detail 均不含口令/密码/公钥原文/私钥/凭据；`package_names` 为白名单包名 | worker 写入前统一由 `SanitizeOutputTail` / `SanitizeError` 处理；DTO 无敏感字段 |
| I-07 | **包名白名单与基准一致**：`security_update_install` 的 `package_names` 创建时重新核对属于 `GET /security/update/list` 当前安全更新列表且每个匹配 `^[a-z0-9][a-z0-9+.-]{0,127}$`、非空、去重、≤200；`fail2ban_install` 固定 `["fail2ban"]` | 创建前服务端校验（SEC_040 / SEC_001 / SEC_039）；worker 不再接受外部输入 |

**领域服务**：SecurityTaskService（受理校验 / 互斥 / 列表 / 详情 / 创建同事务 + 审计；FR-01/02）、SecurityTaskWorker（后台执行：取出 pending→running → 调 `SystemPackageGateway.InstallSystemPackages` → 收集逐包结果/输出尾部 → 终态 + 审计；D-05）、SecurityTaskRecover（启动恢复 pending/running→failed + 审计；I-04）、SystemPackageChannel 注入接口（B.5，测试替身）。**编译期常量**：见 §3.4（`SECURITY_TASK_OUTPUT_TAIL_LINES` / `SECURITY_TASK_OUTPUT_TAIL_MAX_BYTES` / `SECURITY_INSTALL_TIMEOUT` / `SECURITY_MAX_UPDATE_PACKAGES` / `SECURITY_LIST_PAGE_SIZE_DEFAULT/MAX`）。

**任务错误文本规约（D-04）**：`task.error` = `SEC_043: fail2ban 安装失败[: <reason>]` 或 `SEC_044: 安全更新安装失败[: <reason>]`；重新发起 = 新任务；无取消。**任务创建入口**：`POST /security/fail2ban/install`（action=fail2ban_install，见 §4.3.2）与 `POST /security/update/install`（action=security_update_install，见 §4.6.2），二者共用 `SecurityTaskService.CreateTask(tx, req)` 编排（平台校验 → 通道校验 → 业务前置 → 互斥 SEC_041 → INSERT pending → 审计 security_task_created → 提交后启动 worker）。

#### 4.1.2 状态模型

本聚合根唯一状态机 `security_task_status`（四态；⚠️A13）：

| 当前状态 | 目标状态 | 触发 | 备注 |
|---------|---------|------|------|
| （无） | pending | `POST /security/fail2ban/install` 或 `POST /security/update/install` 受理成功（创建任务同事务） | 与互斥判定同事务原子（I-01/I-02）；返回 taskId |
| pending | running | 后台 worker 取出任务开始执行（调 `SystemPackageGateway.InstallSystemPackages`） | `WHERE id=? AND status='pending'`；写 `started_at`/`updated_at` |
| running | succeeded | 全部包成功（`fail2ban_install`：安装成功；`security_update_install`：全部选中包 `succeeded`） | 终态；`result.packages[]` / 计数 / `rebootRequired` / `output_tail` 定格；`security_task_finished`（success）同事务 |
| running | failed | 任一包失败 / 系统包通道错误 / 包管理器非零退出 / 超时 / IO 异常 | 终态；`error`=SEC_043/044 文本 + `output_tail` + `result`（已执行部分）定格；`security_task_finished`（failure）同事务 |
| running | failed | 面板重启恢复（启动扫描 running） | `error='面板重启中断'`；`security_task_finished`（failure）审计；不自动重试 |
| pending | failed | 面板重启恢复（启动扫描遗留 pending） | 同上（一并终态化防互斥死锁） |

**驳回/撤回/取消**：无（OUT；任务不可取消）。**状态变更历史**：无独立状态历史表；状态时间线（createdAt / startedAt / finishedAt）随聚合字段保留，操作/终态历史经审计日志（security_task_created / security_task_finished）追溯；任务台账全量保留（无清理任务）。**状态触发角色**：仅管理员（`security.manage`，经 FR-06 / FR-18 写接口受理）；worker/启动恢复为系统机制；只读用户可查看状态（ADR-018）。

#### 4.1.3 子流程设计

无子流程（domain-model v1.40 第四部分）：`fail2ban 安装` 与 `安全更新安装` 的任务状态机为 `security_task` 聚合根本体；任务 worker 为后台机制链路（创建即触发、非定时调度）。**无状态历史子流程、无审批子流程。**

#### 4.1.4 接口设计

**接口清单（本聚合 2 个读接口；创建入口见 §4.3.2 / §4.6.2）**：

| 接口 | 方法 | 权限键 | 说明 |
|------|------|--------|------|
| /security/task/list | GET | security.view | 安全任务列表（筛选/分页 + inFlightTaskId） |
| /security/task/detail | GET | security.view | 安全任务详情（逐包结果/输出尾部/失败原因/重启提示） |

**跨接口复用规则**：
- **任务读取统一**：`task/list` 与 `task/detail` 共用 `SecurityTaskSummary` 构造器；`packageCount`/`succeededCount`/`failedCount`/`rebootRequired` 读时由 `package_names` / `result` 派生；空串 DB 字段在 DTO 输出 `null`。
- **任务 ID 校验统一**：`taskId` 缺失/非正整数 → SEC_001（data.fields）；不存在 → SEC_042（data.taskId）。
- **任务错误文本统一**：`error` 由 worker/恢复按 D-04 构造；`outputTail` 保持字符串（空串=无输出）；不返回任何凭据/密码/私钥。
- **平台不适用**：`task/list`、`task/detail` 仅读 SQLite 台账，不返回 SEC_002（D-25）。

1. **GET /security/task/list**
   - query：`{action?: security_task_action, status?: security_task_status, page?: number（默认 1，≥1）, pageSize?: number（默认 20，1~100）}`；非法枚举/筛选/分页越界 → SEC_001（data.fields）。
   - 处理：按 `created_at DESC, id DESC` 分页查询 `security_task`；逐项派生计数；`inFlightTaskId` = 当前 `status IN ('pending','running')` 的任务 id（至多一个，I-01）或 `null`。
   - 响应 data：`SecurityTaskListData`（见下）。
   - 审计：—（查看类）。
   - 错误：SEC_001 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "items": [ { "id": 7, "action": "security_update_install", "status": "running",
       "requestedBy": "admin", "packageCount": 2, "succeededCount": 0, "failedCount": 0, "rebootRequired": null,
       "createdAt": "2026-12-26T08:00:00Z", "startedAt": "2026-12-26T08:00:01Z", "finishedAt": null, "error": null } ],
       "total": 1, "page": 1, "pageSize": 20, "inFlightTaskId": 7, "generatedAt": "2026-12-26T08:00:05Z" } }
     ```

2. **GET /security/task/detail**
   - query：`{taskId: number}`（必填正整数；缺失/非法 → SEC_001）。
   - 处理：查 `security_task WHERE id=?`（不存在 → SEC_042）；解析 `package_names` 与 `result`；派生计数与 `packageResults`；`error` 空串 → `null`。
   - 响应 data：`SecurityTaskDetail`（`id, action, status, requestedBy, packageCount, succeededCount, failedCount, rebootRequired, createdAt, startedAt, finishedAt, error, packageNames, packageResults, outputTail`）。
   - 审计：—（查看类）。
   - 错误：SEC_001 / SEC_042 / AUTH_001/002/008 / RATE_LIMITED。
   - 说明：两角色可看（ADR-018）；`packageResults` 为 `SecurityTaskPackageResult[]`（未终态=[]）；`outputTail` 已脱敏截断；`error` 含固定消息（SEC_043/044）或「面板重启中断」，不含密码/凭据。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "id": 7, "action": "security_update_install", "status": "failed",
       "requestedBy": "admin", "packageCount": 2, "succeededCount": 1, "failedCount": 1, "rebootRequired": false,
       "createdAt": "2026-12-26T08:00:00Z", "startedAt": "2026-12-26T08:00:01Z", "finishedAt": "2026-12-26T08:03:00Z",
       "error": "SEC_044: 安全更新安装失败: openssl 安装失败",
       "packageNames": ["openssl", "curl"],
       "packageResults": [ { "name": "openssl", "currentVersion": "3.0.2-0ubuntu1.10", "targetVersion": "3.0.2-0ubuntu1.15", "result": "failed", "error": "dpkg: error processing package openssl (--configure)" },
                           { "name": "curl", "currentVersion": "7.81.0-1ubuntu1.15", "targetVersion": "7.81.0-1ubuntu1.19", "result": "succeeded", "error": null } ],
       "outputTail": "Reading package lists...\nBuilding dependency tree...\nE: Sub-process /usr/bin/dpkg returned an error code (1)" } }
     ```

#### 4.1.5 领域事件与集成

无 MQ、无领域事件（单机面板；审计为进程内 OHS 出站调用）。

**仓储契约（SecurityTaskRepo）**：

```go
type SecurityTaskRepo interface {
    Create(tx *sql.Tx, task *SecurityTask) (int64, error)                 // INSERT（pending）；同事务占互斥（I-01/I-02）
    GetByID(ctx context.Context, id int64) (*SecurityTask, error)          // SELECT 单行（不存在 → ErrNotFound → SEC_042）
    List(ctx context.Context, f TaskFilter) ([]*SecurityTask, int64, error) // action/status 筛选 + 分页（created_at DESC, id DESC）
    InFlight(ctx context.Context) (*SecurityTask, error)                   // SELECT WHERE status IN ('pending','running') LIMIT 1
    MarkRunning(tx *sql.Tx, id int64, at time.Time) error                 // pending→running（WHERE status='pending'）
    Finish(tx *sql.Tx, id int64, p FinishPayload) error                   // running→终态 + result/error/output_tail/finished_at（WHERE status='running'）
    RecoverInFlightOnStart(ctx context.Context) (int, error)              // 启动扫描：pending/running → failed（error=面板重启中断）+ 审计（I-04）
}
```

**关联域调用（出站，进程内 OHS）**：`AuditService.Record`（account-auth，R-03，任务创建/终态同事务）；`SystemPackageGateway.InstallSystemPackages`（env-mgmt，B.5，D-05；worker 后台上下文，超时 600s）。**被调用契约**：无（不对外提供 OHS；页面经 HTTP 接口）。

---

### 4.2 SSH 安全防护（投影实体：ssh_security_item / ssh_authorized_key）

#### 4.2.1 领域模型

**表结构组合**：无表（零台账；sshd 配置与 `sshd -T` 为事实源，零写库；备份文件为存储载体非领域对象）。

**受管安全项（ssh_security_item，12 键；编译期常量 `SECURITY_SSH_MANAGED_KEYS`）**：

| 受管键（API） | sshd 指令 | 类型 / 取值 | 校验规则 | 默认回显（sshd -T 缺省时） | 风险标记 |
|--------------|-----------|-------------|---------|--------------------------|---------|
| `port` | `Port` | integer 1~65535（单端口） | 整数且 1~65535；不得被占用（in_use）或等于面板监听端口（panel_port）→ SEC_012；变更须 confirmDanger | `"22"`（D3 常量；以 `sshd -T` 实际输出为准） | 高风险（port_change） |
| `permitRootLogin` | `PermitRootLogin` | `ssh_permit_root_login`（yes / no / prohibit-password / forced-commands-only） | ∈ 枚举池 `ssh_permit_root_login`；设为 no / prohibit-password 或 yes 须 confirmDanger | `"prohibit-password"` | 高风险（disable_root_login / enable_root_login） |
| `passwordAuthentication` | `PasswordAuthentication` | boolean（API 传 true/false；sshd 写 yes/no） | 布尔；设为 false 须 confirmDanger；合并后与 pubkeyAuthentication 同时 false → 硬拒绝 SEC_011；无可用公钥时须 acknowledgeNoKeys | `true`（sshd 默认 yes） | 高风险（disable_password_auth / no_usable_keys） |
| `pubkeyAuthentication` | `PubkeyAuthentication` | boolean | 布尔；设为 false 须 confirmDanger；与 passwordAuthentication 同时 false → SEC_011 | `true` | 高风险（disable_pubkey_auth） |
| `permitEmptyPasswords` | `PermitEmptyPasswords` | boolean | 布尔；设为 true（允许空口令）须 confirmDanger | `false` | 高风险（enable_empty_passwords） |
| `maxAuthTries` | `MaxAuthTries` | integer 1~10 | 整数 1~10 | `6` | 常规 |
| `maxSessions` | `MaxSessions` | integer 1~100 | 整数 1~100 | `10` | 常规 |
| `loginGraceTime` | `LoginGraceTime` | integer 0~600（秒） | 整数 0~600 | `120` | 常规 |
| `clientAliveInterval` | `ClientAliveInterval` | integer 0~3600（秒） | 整数 0~3600 | `0` | 常规 |
| `clientAliveCountMax` | `ClientAliveCountMax` | integer 0~100 | 整数 0~100 | `3` | 常规 |
| `allowUsers` | `AllowUsers` | string[]（空白分隔模式；≤64 项，每项 ≤128 字符，`^[A-Za-z0-9_.@*?-]+$`） | 数组或空白分隔字符串均可（服务端规范化为数组）；空数组=清除受管值；`allowUsers` 与 `denyUsers` 存在同项冲突 → SEC_001（data.fields，避免语义矛盾） | `[]`（未设置，不写指令） | 常规 |
| `denyUsers` | `DenyUsers` | string[]（同 allowUsers） | 同上 | `[]`（未设置，不写指令） | 常规 |

> **默认回显说明**：上表默认值为编译期常量 `SECURITY_SSH_DEFAULTS`（已定稿，值见上表与 §3.4 常量表；实现期在 Debian/Ubuntu/RHEL OpenSSH 实机核对，见 PRD 待对齐-5）；`GET /security/ssh/status` 的 `managedItems[].effectiveValue` 统一为字符串表示：布尔 `"yes"`/`"no"`、整数十进制字符串、列表以单空格连接（空列表 `""`）；`source` = `"file"`（由 `sshd -T` 输出或受管配置明确给出）/ `"default"`（未输出按默认表回显）。`ssh/update` 的 `changes` 传 **API 类型**（port 数字、boolean、number、string[]、permitRootLogin 字符串），服务端合并后转为 sshd 指令值写回。

**写入落点与管线（D-06）**：

- **drop-in 优先**：`/etc/ssh/sshd_config.d/00-dougong.conf`（常量 `SECURITY_SSH_DROPIN_DIR` / `SECURITY_SSH_DROPIN_FILE`）；前置：主配置 `Include` 解析后覆盖 `/etc/ssh/sshd_config.d/*.conf` 且目录可写（`include.detected=true`、`dropInDirWritable=true`）；文件内容仅包含受管键的当前目标值（未设置的 allowUsers/denyUsers 不写）；仅写本次合并后的受管键集合（读取既有受管文件合并，未修改键保留，空数组清除对应键）。
- **主配置回退**：无 Include 或目录未被加载/不可写时，写入 `/etc/ssh/sshd_config` 的受控块（`# BEGIN dougong managed` … `# END dougong managed`，仅受管键，保留其余行/注释原样）；主配置受控块损坏/重复 → 拒绝写入（SEC_006，data.reason=managed_block_corrupt）。
- **写回管线**：改前备份（复制目标原文件到 `{面板数据目录}/security-backup/sshd/<yyyyMMdd-HHmmss>/<basename>`，目录 0700 / 文件 0600；同目标保留最近 20 份，写入时裁剪最旧；备份失败 → SEC_005 不写入）→ 临时文件同目录原子写（权限沿用原文件或 0644）→ `sshd -t`（参数数组，超时 10s）→ 失败恢复备份（原文件不存在则删除新建文件）并尽力重试 `sshd -t` → SEC_007 → reload（`SysdGateway.ReloadUnit(unitName)` 优先；不支持/失败回退 `RestartUnit(unitName)`）→ 失败恢复备份并尽力重载原配置 → SEC_008 → `sshd -T` 生效值复核（本次受管键均等于期望值）→ 不一致恢复备份 → reload → SEC_009 → 读取服务状态 `GetUnit` → 写审计 `sshd_config_updated`。
- **备份保留**：每目标文件最近 20 份（`SECURITY_BACKUP_KEEP`）；不提供手动恢复界面（D1 口径，D2 可复核）。
- **防锁死风险项（`SEC_004 data.risks`）**：`{code, message}`，可能 code：`port_changed`、`firewall_not_allowing_port`（firewall OHS 返回未放行或调用失败未知时给出）、`selinux_port_unlabeled`（enforcing 且未标注；附建议命令文本，不自动执行）、`active_ssh_sessions`（当前存在 SSH 活跃会话）、`disable_password_auth`、`no_usable_keys`（关闭密码登录且未检测到可用公钥；同时 `data.needNoKeysAck=true`）、`disable_pubkey_auth`、`disable_root_login`、`enable_root_login`、`enable_empty_passwords`。服务端仅对**合并后生效值发生变化**的键计算风险；幂等无变化（合并后目标值与当前生效值完全相同）→ 不要求 `confirmDanger`，直接返回 `changed=false` 成功（不产生变更）。
- **SSH 活跃会话读取**：`who` / `ss`（参数数组，失败则忽略该 risk；不阻断除硬拒绝外保存）。

**SSH 公钥条目（ssh_authorized_key）**：

| 字段 | 类型 | 说明 |
|------|------|------|
| user | string | 用户名（root 或 UID 1000~65533） |
| uid | number | 对应用户 uid |
| home | string | `/etc/passwd` 家目录（白名单根 `root` 家目录 `/root` 与常规家目录；EvalSymlinks 防穿越） |
| key.type | ssh_key_type | 密钥类型（白名单 7 值） |
| key.fingerprint | string | SHA256 指纹（`SHA256:<base64-no-padding>`，服务端计算；**不返回公钥 base64 原文**） |
| key.comment | string | 注释（≤128 字符，可空字符串） |
| key.line | number | 在 authorized_keys 中的行号（1 起） |
| permission | object | `{sshDirExists, sshDirMode, authorizedKeysExists, authorizedKeysMode, ownerOk, compliant, symlinkBlocked}`；mode 形如 `"700"` / `"600"` / null |

**路径与权限规则**：仅 `<home>/.ssh/authorized_keys`；`.ssh` 或文件为符号链接 → SEC_017；`.ssh` 不存在 → 权限状态 `sshDirExists=false`；添加时自动创建 `.ssh`（0700，属主 user:主组），文件不存在创建（0600）；已有文件保持原权限/属主（若不合规不自动改，由 fix-permissions 修正）；文件 >1 MiB → SEC_017；删除按指纹定位，同指纹多行一并删除并响应 `remainingCount`；添加保留原文件内容与行序、确保换行结尾，追加新行；同指纹重复 → SEC_015；解析忽略空行与 `#` 注释行；options/证书/ssh-dss 拒绝（SEC_014）；公钥内容不回显、不落审计/日志。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-08 | **SSH 写回先备份后变更**：备份失败不写目标文件（SEC_005） | 写前备份步骤；失败即中止 |
| I-09 | **SSH 校验/重载/生效复核失败自动回滚**：`sshd -t` 失败恢复备份（SEC_007）；reload/重启失败恢复备份并重载（SEC_008）；`sshd -T` 生效值不一致恢复备份并重载（SEC_009）；回滚本身失败 → SEC_010（需人工介入） | 写回管线顺序执行；异常路径统一恢复逻辑 |
| I-10 | **防锁死硬拒绝**：密码登录与公钥登录合并后同时关闭 → SEC_011；新端口占用/等于面板端口 → SEC_012；不受 `confirmDanger` 绕过 | 请求校验顺序：字段校验 → 合并生效值 → 硬拒绝 → 风险确认 → 写回 |
| I-11 | **公钥敏感与路径安全**：不返回公钥原文、永不接触私钥；仅操作 `root` + 普通登录用户 `authorized_keys`；路径白名单 + EvalSymlinks + 符号链接拒绝；类型白名单 + 拒绝 options/证书 | DTO 仅 type/fingerprint/comment；路径校验失败 SEC_017；格式校验失败 SEC_014 |
| I-12 | **SSH 配置幂等与写互斥**：目标值已生效 → `changed=false`（不写、不重载、不记审计）；同一时刻仅一个 SSH 写操作（SEC_003，data.scope="ssh"） | 服务层比较合并生效值；进程内互斥锁 |
| I-13 | **不自动越权动作**：不自动修改防火墙规则、不自动修改 SELinux 标签、不自动断开当前 SSH 会话；防火墙/SELinux/会话仅只读检查并作为风险提示 | 写回路径无防火墙/SELinux/会话变更调用 |

**领域服务**：SshConfigService（Include 探测 / 受管 12 键读取与合并 / 写回管线 / 防锁死校验与风险计算 / 备份裁剪；FR-03/04）、SshKeyService（可管理用户与路径安全 / 公钥解析指纹 / 增删与权限修正 / 备份；FR-05）、SSH 写互斥锁；依赖 `SysdGateway`（B.4）、`FirewallAllowanceGateway`（B.3）、`AuditService.Record`（B.1）；编译期常量见 §3.4（`SECURITY_SSH_*` / `SECURITY_BACKUP_*` / `SECURITY_AUTHORIZED_KEYS_MAX_BYTES`）。

#### 4.2.2 接口设计

**接口清单（7 个：读 4 + 写 3；SSH 状态/原文/更新 + 公钥 4）**：

| 接口 | 方法 | 权限键 | 对应 FR |
|------|------|--------|---------|
| /security/ssh/status | GET | security.view | FR-03 |
| /security/ssh/config | GET | security.view | FR-03 |
| /security/ssh/update | POST | security.manage | FR-04 |
| /security/ssh-key/list | GET | security.view | FR-05 |
| /security/ssh-key/add | POST | security.manage | FR-05 |
| /security/ssh-key/delete | POST | security.manage | FR-05 |
| /security/ssh-key/fix-permissions | POST | security.manage | FR-05 |

**跨接口复用规则**：
- **SSH 状态/配置读**：`ssh/status` 与 `ssh/config` 共用 Include 解析结果；白名单文件读取统一上限；`ssh/update`/`ssh-key/*` 共用对象范围与路径校验工具。
- **硬拒绝与确认顺序**：写接口通用顺序：字段校验（SEC_001）→ 平台（SEC_002）→ 写互斥（SEC_003）→ 对象存在/范围（SEC_013 / SEC_023 / SEC_024 / SEC_017）→ 硬拒绝（SEC_011 / SEC_012）→ 幂等检查（合并目标与当前生效值完全相同 → 不要求 confirmDanger，直接返回 changed=false 成功）→ 风险计算 → 风险确认（SEC_004）→ 备份（SEC_005）→ 写入（SEC_006）→ 校验/回滚（SEC_007/008/009/010）→ 审计。对象前置检查与读取当前值的先后按各接口明细执行（如 `ssh/update` 先做 sshd 已安装检查 SEC_013 再取写互斥（SEC_003），并在写互斥后读取当前生效值合并（不可读 → SEC_006））。
- **DTO 可空统一**：空串/无值输出 `null`（`version`/`unitName`/`activeState`/`error`/`backupFile`/`serviceState`/`sshDirMode` 等）；`effectiveItems`/`keys`/`fixed`/`skipped` 始终数组。

1. **GET /security/ssh/status**
   - query：无。
   - 处理：平台检查（SEC_002）→ 探测 sshd 可执行/版本（`sshd -V` 或 `-v` 参数数组，超时 5s；不可用则 `installed=false` 返回，不报错）→ 服务单元解析（`sshd.service` 优先，`GetUnit` 未命中回退 `ssh.service`；SysdGateway）→ Include 解析（主配置 `Include` → 已包含的 `/etc/ssh/*` 白名单文件清单与 dropInDirWritable）→ 若已安装执行 `sshd -T` 解析 12 项受管键生效值（失败 → SEC_006 data.reason=`sshd_t_failed`）→ 组装 `managedItems`（缺失按默认表回显）。
   - 响应 data：`SshStatusData`——`{sshd:{installed, version, unitName, activeState, subState, enabledState}, include:{detected, dropInDir, dropInDirWritable, files:[string]}, dropInFile:"/etc/ssh/sshd_config.d/00-dougong.conf", managedItems:[SshManagedItem], generatedAt}`；`SshManagedItem{key, effectiveValue, source:"file"|"default"}`。
   - 审计：—；错误：SEC_002 / SEC_006 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "sshd": { "installed": true, "version": "OpenSSH_9.6p1", "unitName": "ssh.service",
       "activeState": "active", "subState": "running", "enabledState": "enabled" },
       "include": { "detected": true, "dropInDir": "/etc/ssh/sshd_config.d", "dropInDirWritable": true, "files": ["/etc/ssh/sshd_config.d/50-cloud-init.conf"] },
       "dropInFile": "/etc/ssh/sshd_config.d/00-dougong.conf",
       "managedItems": [ { "key": "port", "effectiveValue": "22", "source": "file" }, { "key": "permitRootLogin", "effectiveValue": "prohibit-password", "source": "default" } ],
       "generatedAt": "2026-12-26T08:00:00Z" } }
     ```

2. **GET /security/ssh/config**
   - query：无。
   - 处理：平台（SEC_002）；读取主配置与已包含 drop-in 原文（白名单路径，常规文件非符号链接；单文件 ≤131072 字节、总量 ≤262144 字节，超限截断并标注 `truncated`）；文件不存在 → 不列入 `files`（不报错）；存在但不可读 → SEC_006。
   - 响应 data：`SshConfigData { files: [{path, role:"main"|"dropin", content, sizeBytes, truncated}], totalSizeBytes, generatedAt }`。
   - 审计：—；错误：SEC_002 / SEC_006 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "files": [ { "path": "/etc/ssh/sshd_config", "role": "main", "content": "Include /etc/ssh/sshd_config.d/*.conf\nPort 22\n...", "sizeBytes": 1234, "truncated": false } ], "totalSizeBytes": 1234, "generatedAt": "2026-12-26T08:00:00Z" } }
     ```

3. **POST /security/ssh/update**
   - 请求体：`{changes: object, confirmDanger?: boolean, acknowledgeNoKeys?: boolean}`；`changes` 为受管键子集（至少 1 项，值类型按 §4.2.1：port number、permitRootLogin string、boolean 键 boolean、整数键 number、allowUsers/denyUsers string[]）；未知键/类型错/范围错 → SEC_001（data.fields）；`port` 变更且请求带 `confirmDanger` 时先校验硬拒绝。
   - 校验顺序：字段校验（SEC_001）→ 平台（SEC_002）→ sshd 已安装/单元可用（SEC_013）→ 写互斥（SEC_003 scope="ssh"）→ 读取当前生效值合并（不可读 → SEC_006）→ 硬拒绝：合并后 passwordAuthentication=false && pubkeyAuthentication=false → SEC_011；含 port 且占用/等于面板端口 → SEC_012（data.reason）；→ 幂等：合并目标与当前生效值完全相同 → 返回 `{changed:false, appliedKeys:[], backupFile:null, reloaded:false, serviceState:null, effectiveItems: 当前}`（不写不重载不记审计）→ 风险计算（§4.2.1；含端口防火墙/SELinux/活跃会话、no_usable_keys）→ 如需确认而 `confirmDanger!=true` 或 `acknowledgeNoKeys!=true`（当 needNoKeysAck）→ SEC_004（`data.risks`、`data.needNoKeysAck?`）→ 写回管线（备份 SEC_005 → 写入 SEC_006 → `sshd -t` SEC_007 → reload/restart SEC_008 → `sshd -T` 复核 SEC_009 → 回滚失败 SEC_010）→ 审计 `sshd_config_updated`。
   - 响应 data：`SshUpdateResult { changed: boolean, appliedKeys: string[], backupFile: string|null, reloaded: boolean, serviceState: {unitName, activeState, subState, enabledState}|null, effectiveItems: SshManagedItem[] }`。
   - 审计：成功且 changed=true → `sshd_config_updated`（detail 见 §3.4）；幂等/失败不写。
   - 错误：SEC_001 / SEC_002 / SEC_003 / SEC_004 / SEC_005 / SEC_006 / SEC_007 / SEC_008 / SEC_009 / SEC_010 / SEC_011 / SEC_012 / SEC_013 / AUTH_001/002/003/008 / RATE_LIMITED。
   - JSON 示例：
     ```jsonc
     // request（首次不带确认 → 返回 SEC_004；确认后重试）
     { "changes": { "port": 2222, "passwordAuthentication": false, "permitRootLogin": "prohibit-password" }, "confirmDanger": false, "acknowledgeNoKeys": false }
     { "changes": { "port": 2222, "passwordAuthentication": false, "permitRootLogin": "prohibit-password" }, "confirmDanger": true, "acknowledgeNoKeys": true }
     // response SEC_004（首次）
     { "code": "SEC_004", "message": "该操作风险较高，请确认后再提交", "data": { "risks": [
       { "code": "port_changed", "message": "SSH 端口将从 22 改为 2222" },
       { "code": "firewall_not_allowing_port", "message": "防火墙尚未放行 2222/tcp，变更后可能无法通过防火墙访问 SSH" },
       { "code": "disable_password_auth", "message": "变更后将仅允许公钥登录" } ], "needNoKeysAck": true } }
     // response（确认后成功）
     { "code": 0, "message": "ok", "data": { "changed": true, "appliedKeys": ["port", "passwordAuthentication", "permitRootLogin"],
       "backupFile": "{面板数据目录}/security-backup/sshd/20261226-080000/00-dougong.conf", "reloaded": true,
       "serviceState": { "unitName": "ssh.service", "activeState": "active", "subState": "running", "enabledState": "enabled" },
       "effectiveItems": [ { "key": "port", "effectiveValue": "2222", "source": "file" } ] } }
     ```

4. **GET /security/ssh-key/list**
   - query：`{user?: string}`（缺省列出全部可管理用户；`user` 非法 → SEC_001；指定用户不存在 → SEC_023；指定系统账号（不在 root + UID 1000~65533）→ SEC_024）。
   - 处理：平台（SEC_002）；可管理用户 = root + UID 1000~65533（按 `/etc/passwd` 升序 UID 排序）；逐用户解析 home 路径安全（符号链接/越界 → 该用户 `error` 标记 + `permission.symlinkBlocked=true`，不阻断其他用户）；读取 `authorized_keys`（≤1 MiB）解析合法公钥 → `keys[]`；计算权限状态。
   - 响应 data：`SshKeyListData { users: [{user, uid, home, keys:[{type, fingerprint, comment, line}], permission:{sshDirExists, sshDirMode, authorizedKeysExists, authorizedKeysMode, ownerOk, compliant, symlinkBlocked}, error: string|null}], generatedAt }`。
   - 审计：—；错误：SEC_001 / SEC_002 / SEC_023 / SEC_024 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "users": [ { "user": "root", "uid": 0, "home": "/root",
       "keys": [ { "type": "ssh-ed25519", "fingerprint": "SHA256:uNiVztksCsDhcc0u9e8BujQXVUpKZIDTMczCvj3tD2s", "comment": "admin@example.com", "line": 1 } ],
       "permission": { "sshDirExists": true, "sshDirMode": "700", "authorizedKeysExists": true, "authorizedKeysMode": "600", "ownerOk": true, "compliant": true, "symlinkBlocked": false }, "error": null } ], "generatedAt": "2026-12-26T08:00:00Z" } }
     ```

5. **POST /security/ssh-key/add**
   - 请求体：`{user: string, publicKey: string, confirmDanger?: boolean}`。
   - 校验顺序：字段（user/publicKey 非空、publicKey ≤4096 字符单行；未知字段忽略/严格绑定）→ SEC_001；平台 SEC_002；写互斥（scope="ssh-key"）SEC_003；user 存在（SEC_023）/可管理（SEC_024）；确认（`confirmDanger!=true` → SEC_004 risks=[{code:"ssh_key_add", message}]）；公钥解析校验（SEC_014）；路径安全（SEC_017）；重复（SEC_015）；幂等不适用（重复即拒绝）；备份（SEC_005）→ 写文件（SEC_006；创建 `.ssh` 0700 / 文件 0600 / 属主 user:主组）→ 写后权限确认 → 审计 `ssh_key_added`。
   - 响应 data：`{user, added:true, key:{type, fingerprint, comment, line}, permission:{...}}`。
   - 审计：`ssh_key_added`；错误：SEC_001/002/003/004/005/006/014/015/017/023/024/AUTH/RATE_LIMITED。
   - JSON 示例：
     ```json
     // request
     { "user": "root", "publicKey": "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl admin@example.com", "confirmDanger": true }
     // response
     { "code": 0, "message": "ok", "data": { "user": "root", "added": true, "key": { "type": "ssh-ed25519", "fingerprint": "SHA256:uNiVztksCsDhcc0u9e8BujQXVUpKZIDTMczCvj3tD2s", "comment": "admin@example.com", "line": 2 }, "permission": { "sshDirExists": true, "sshDirMode": "700", "authorizedKeysExists": true, "authorizedKeysMode": "600", "ownerOk": true, "compliant": true, "symlinkBlocked": false } } }
     ```

6. **POST /security/ssh-key/delete**
   - 请求体：`{user: string, fingerprint: string, confirmDanger?: boolean}`；fingerprint 须匹配 `^SHA256:[A-Za-z0-9+/]{43}$`（否则 SEC_001 fields）。
   - 校验顺序：字段 → 平台 → 互斥 → user 存在/可管理 → 确认（SEC_004 risks=[{code:"ssh_key_delete", message, fingerprint}]）→ 路径安全（SEC_017）→ 指纹不存在（SEC_016）→ 备份（SEC_005）→ 写文件（SEC_006）→ 审计 `ssh_key_deleted`。
   - 响应 data：`{user, deleted:true, fingerprint, remainingCount}`。
   - 审计：`ssh_key_deleted`；错误：SEC_001/002/003/004/005/006/016/017/023/024/AUTH/RATE_LIMITED。
   - JSON 示例：`{ "user": "root", "fingerprint": "SHA256:uNiVztksCsDhcc0u9e8BujQXVUpKZIDTMczCvj3tD2s", "confirmDanger": true }` → `{ "user": "root", "deleted": true, "fingerprint": "SHA256:…", "remainingCount": 1 }`。

7. **POST /security/ssh-key/fix-permissions**
   - 请求体：`{user?: string, confirmDanger?: boolean}`（缺省 `user` = 全部可管理用户中发现的权限/属主问题）。
   - 校验顺序：字段（若传 user 非空）→ 平台 → 互斥 → 若传 user：存在/可管理（SEC_023/024）；确认（SEC_004 risks=[{code:"ssh_key_fix_permissions", message}]）；遍历目标用户：仅对 `.ssh` / `authorized_keys` 存在且非符号链接者修正 `.ssh` 700、`authorized_keys` 600、属主 user:主组；符号链接/非常规文件 → skipped（reason=`symlink_or_invalid`）；权限/属主已合规 → 不计入 fixed；无内容修改（不生成内容备份）；`changed=false` 时不写审计。
   - 响应 data：`SshKeyFixResult { changed: boolean, fixed: [{user, changes:[string]}], skipped: [{user, reason}] }`（changes 为编译期字符串，如 `"ssh_dir_mode:755->700"`、`"authorized_keys_mode:644->600"`、`"owner:root:root"`）。
   - 审计：成功且 changed=true → `ssh_key_permission_fixed`（object_id = user 或 `"all"`）；错误：SEC_001/002/003/004/006/017/023/024/AUTH/RATE_LIMITED。
   - JSON 示例：
     ```json
     // request
     { "user": "root", "confirmDanger": true }
     // response
     { "code": 0, "message": "ok", "data": { "changed": true, "fixed": [ { "user": "root", "changes": ["authorized_keys_mode:644->600"] } ], "skipped": [] } }
     ```

---

### 4.3 fail2ban 登录防护（投影实体：fail2ban_jail / fail2ban_ban）

#### 4.3.1 领域模型

**表结构组合**：无表（零台账；fail2ban 配置与 `fail2ban-client` / systemd / journal 实况为事实源；受管 `jail.d` 文件与日志为文件事实源；备份文件为存储载体非领域对象）。

**fail2ban jail（fail2ban_jail）**：标识=jail 名（`sshd` 受管可写参数，其余 jail 只读展示）；只读字段：`name`、`enabled`（bool|null）、`bannedCount`（number|null，统计失败为 null）、`total`（number|null，可选）；sshd jail 受管 5 参数（`JailParams`）：

| 参数（API） | fail2ban 键 | 类型 / 取值 | 校验规则 | 受管缺省回显（D-10 常量 `SECURITY_FAIL2BAN_DEFAULT_PARAMS`） |
|------------|------------|-------------|---------|--------------------------------------------------------|
| `enabled` | `enabled` | boolean | 布尔（写 `true`/`false`） | `false` |
| `maxretry` | `maxretry` | integer 1~20 | 整数 1~20 | `5` |
| `findtime` | `findtime` | integer 60~31536000（秒） | 整数 60~31536000 | `600` |
| `bantime` | `bantime` | integer 60~31536000（秒；不接受 -1） | 整数 60~31536000 | `600` |
| `ignoreip` | `ignoreip` | string[]（≤64 项；每项合法 IPv4/IPv6 或 CIDR） | 逐项 IP/CIDR 校验（拒绝主机名/通配/空白项）；空格分隔渲染 | `[]` |

- **受管落点与文件格式**（`/etc/fail2ban/jail.d/99-dougong-sshd.local`）：仅生成 `[sshd]` 段与受管键；值规范化（布尔 `true`/`false`、整数十进制、ignoreip 以单空格连接；**空数组时省略该键**，不写 `ignoreip` 行）；不写其他 jail 与注释外内容；示例：
  ```ini
  [sshd]
  enabled = true
  maxretry = 5
  findtime = 600
  bantime = 3600
  ignoreip = 127.0.0.1/8 ::1 203.0.113.10
  ```
- **读取口径**：`jail/get` 先读受管文件 `[sshd]` 段受管键；缺失键按 `SECURITY_FAIL2BAN_DEFAULT_PARAMS` 回显；`managedFileExists=false` 时全量默认值；`managedFile` 返回常量路径。`jail/update` 部分更新：读取当前受管文件（不存在→默认基线）→ 合并请求 params → 规范化渲染 → 若渲染内容与现有文件完全相同 → `changed=false` 幂等（不写不重启不记审计）；否则写回管线。未安装 → 读接口 `{installed:false, params:null}`；写接口 SEC_018。
- **写回管线**：备份受管文件（若存在）到 `{面板数据目录}/security-backup/fail2ban/<yyyyMMdd-HHmmss>/<basename>`（保留 20 份）→ 临时文件原子写 → `fail2ban-client -t`（参数数组，超时 10s）→ 失败恢复备份（若原不存在则删除）→ SEC_007（data.target=`fail2ban_jail`）→ 重启 `fail2ban.service`（`SysdGateway.RestartUnit`）→ 失败恢复备份并尽力重启原配置 → SEC_008；状态确认（`fail2ban-client status sshd` 可读性检查失败不改变已成功保存的结果，仅在服务日志记录 warning；响应 `unit` 由 `GetUnit("fail2ban.service")` 读取，失败则 `unit:null`）；写审计 `fail2ban_jail_updated`。
- **fail2ban 封禁条目（fail2ban_ban）**：标识 = jail 名 + IP；字段：`jail`（当前恒 `sshd`）、`ip`（IPv4/IPv6 字面量）。来源 `fail2ban-client status sshd` 的 `Banned IP list` 解析（不同版本输出容错：按 `Banned IP list:` 行或 `Currently banned` 区段解析，解析失败 SEC_020）；其他 jail 仅概览计数（不暴露封禁 IP 列表，不解封）。
- **日志读取**：`/var/log/fail2ban.log`（白名单；常规文件非符号链接；读文件尾部 ≤2 MiB，按 `\n` 切行取最后 `lines` 行（默认 200，1~200），单行超 4096 字节截断；文件不存在/不可读 → `JournalGateway.Read(ctx,"fail2ban.service",...,limit=lines)`；仍不可读 → `unavailable=true` + reason）；响应 `source` = `file` / `journal` / `null`。
- **已装判定**：`fail2ban-client` 可执行存在（LookPath）+ `fail2ban.service` 单元存在（`GetUnit` 非 ErrUnitNotFound）；`status` 响应 `installed` 字段；服务运行态取 `GetUnit.activeState`。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-14 | **仅 sshd jail 可写**：受管文件只写 `[sshd]` 段受管 5 键；不编辑 `jail.conf` / `jail.local` / 其他 jail 文件；不做自定义 filter/jail | 写路径固定常量文件 + 固定键集；未知键 SEC_001；其他 jail 只读 |
| I-15 | **fail2ban 写回先备份、校验失败回滚**：备份失败不写（SEC_005）；`fail2ban-client -t` 失败恢复备份（SEC_007）；重启失败恢复备份并尽力重启（SEC_008）；回滚失败 SEC_010 | 写回管线顺序执行；异常恢复逻辑 |
| I-16 | **封禁操作边界**：解封仅限 sshd jail 当前封禁列表中的合法 IP 字面量（非法 SEC_001，未封禁 SEC_021）；不提供手动加封；其他 jail 不解封 | 请求校验 + 当前列表复核 + 参数数组命令 |
| I-17 | **fail2ban 幂等与写互斥**：jail 参数无变化 → changed=false（不写不重启不记审计）；同一时刻仅一个 fail2ban 写操作（SEC_003 scope="fail2ban"）；服务操作/安装失败如实报错（SEC_022/SEC_018） | 服务层比较渲染结果；进程内互斥锁 |

**领域服务**：Fail2banService（安装探测 / 服务操作 / 状态与日志读取 / 安装任务受理；FR-06/09）、Fail2banJailService（受管 5 参数读取合并渲染 / 写回管线；FR-07）、Fail2banBanService（封禁列表解析 / 解封；FR-08）；依赖 `SysdGateway`（B.4）、`JournalGateway`（B.4）、`SystemPackageGateway`（B.5）、`AuditService.Record`（B.1）；编译期常量见 §3.4（`SECURITY_FAIL2BAN_*` / `SECURITY_BACKUP_*`）。

#### 4.3.2 接口设计

**接口清单（12 个：读 4 + 写 8）**：

| 接口 | 方法 | 权限键 | 对应 FR |
|------|------|--------|---------|
| /security/fail2ban/status | GET | security.view | FR-09 |
| /security/fail2ban/logs | GET | security.view | FR-09 |
| /security/fail2ban/install | POST | security.manage | FR-06 / FR-01 |
| /security/fail2ban/start | POST | security.manage | FR-06 |
| /security/fail2ban/stop | POST | security.manage | FR-06 |
| /security/fail2ban/restart | POST | security.manage | FR-06 |
| /security/fail2ban/enable | POST | security.manage | FR-06 |
| /security/fail2ban/disable | POST | security.manage | FR-06 |
| /security/jail/get | GET | security.view | FR-07 |
| /security/jail/update | POST | security.manage | FR-07 |
| /security/ban/list | GET | security.view | FR-08 |
| /security/ban/unban | POST | security.manage | FR-08 |

**跨接口复用规则**：
- **安装态/运行态统一**：`fail2ban/status`、`jail/get`、`ban/list`、`fail2ban/logs` 共用安装探测与服务状态读取；读接口在未安装/未运行时以标志位/`unavailable` 如实返回（不报错、不伪造空列表正常）。
- **写前置统一**：所有写接口：字段（SEC_001）→ 平台（SEC_002）→ 互斥（SEC_003）→ 安装/运行前置（SEC_018/019）→ 确认（SEC_004）→ 执行；服务操作共用 `SysdGateway` 映射表（start→StartUnit / stop→StopUnit / restart→RestartUnit / enable→EnableUnit / disable→DisableUnit，单元 `fail2ban.service`），失败统一 SEC_022。
- **命令参数数组统一**：`fail2ban-client` 全部经参数数组（R-08）；IP/参数值校验后作为独立 argv；输出解析失败 SEC_020；超时 `SECURITY_CMD_TIMEOUT=10s`。
- **DTO 可空统一**：未安装/未运行/无值时字段显式 `null`；数组始终 `[]`。

1. **GET /security/fail2ban/status**
   - query：无。
   - 处理：平台（SEC_002）；探测安装（fail2ban-client + 单元）；未安装 → `{installed:false, version:null, unit:{unitName:"fail2ban.service", activeState:null, subState:null, enabledState:null}, jails:[], jailsAvailable:false, jailsReason:"fail2ban 未安装", generatedAt}`；已安装 → 版本（`fail2ban-client --version` 解析，失败 null）、`GetUnit("fail2ban.service")`、若 activeState=active 执行 `fail2ban-client status` 解析 jail 名列表并逐 jail 读计数（≤20 个；失败/超时 → `jailsAvailable:false` + `jailsReason`，不报错）。
   - 响应 data：`Fail2banStatusData { installed, version: string|null, unit:{unitName, activeState, subState, enabledState}, jails:[{name, enabled: boolean|null, bannedCount: number|null}], jailsAvailable: boolean, jailsReason: string|null, generatedAt }`。
   - 审计：—；错误：SEC_002 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "installed": true, "version": "1.0.2", "unit": { "unitName": "fail2ban.service", "activeState": "active", "subState": "running", "enabledState": "enabled" }, "jails": [ { "name": "sshd", "enabled": true, "bannedCount": 1 } ], "jailsAvailable": true, "jailsReason": null, "generatedAt": "2026-12-26T08:00:00Z" } }
     ```

2. **GET /security/fail2ban/logs**
   - query：`{lines?: number}`（默认 200，1~200；非法 SEC_001）。
   - 处理：平台（SEC_002）；安装态检查（未安装 → `{source:null, lines:[], unavailable:true, reason:"fail2ban 未安装", generatedAt}`）；优先读 `/var/log/fail2ban.log` 尾部（白名单；常规文件非符号链接；读尾部 ≤2 MiB 取最后 `lines` 行）→ 不可读回退 `JournalGateway.Read(..., "fail2ban.service", ..., limit=lines)`；均不可读 → `unavailable:true` + reason；成功 `source:"file"|"journal"`。
   - 响应 data：`Fail2banLogData { source: "file"|"journal"|null, lines: string[], unavailable: boolean, reason: string|null, generatedAt }`。
   - 审计：—；错误：SEC_001/002 / AUTH_001/002/008 / RATE_LIMITED。
   - JSON 示例：`{ "code": 0, "message": "ok", "data": { "source": "file", "lines": ["2026-12-26 08:00:00,123 fail2ban.server [1]: INFO Starting Fail2ban", "2026-12-26 08:01:00,456 fail2ban.actions [1]: NOTICE [sshd] Ban 203.0.113.10"], "unavailable": false, "reason": null, "generatedAt": "2026-12-26T08:05:00Z" } }`。

3. **POST /security/fail2ban/install**
   - 请求体：`{confirmDanger?: boolean}`（空对象/缺省允许）。
   - 校验顺序：平台 SEC_002；写互斥（scope="fail2ban"）SEC_003；已安装探测：若已安装 → 返回 code 0 `{installed:true, alreadyInstalled:true, taskId:null, action:null, status:null}`（不要求 confirmDanger、不建任务、不记审计）；确认（`confirmDanger!=true` → SEC_004 risks=[{code:"install_package", message:"将通过系统包管理器安装 fail2ban"}]）；系统包通道可用（SEC_036）；状态/在途任务互斥校验（SEC_041 data.taskId）；创建 `fail2ban_install` 任务（同事务 INSERT pending + `security_task_created` 审计）→ 提交后启动 worker → 返回。
   - 响应 data：`Fail2banInstallResult { installed: boolean, alreadyInstalled: boolean, taskId: number|null, action: security_task_action|null, status: "pending"|null }`。
   - 审计：任务创建 `security_task_created`（同事务，由任务服务写）；已安装返回不写审计。
   - 错误：SEC_002/003/004/036/041/AUTH_001/002/003/008/RATE_LIMITED。
   - JSON 示例：
     ```json
     // request
     { "confirmDanger": true }
     // response
     { "code": 0, "message": "ok", "data": { "installed": false, "alreadyInstalled": false, "taskId": 8, "action": "fail2ban_install", "status": "pending" } }
     ```

4. **POST /security/fail2ban/start** / **stop** / **restart** / **enable** / **disable**（5 接口共用形状）
   - 请求体：`{confirmDanger?: boolean}`。
   - 校验顺序：平台 SEC_002；写互斥（scope="fail2ban"）SEC_003；已安装 SEC_018；确认（SEC_004 risks=[{code:"fail2ban_service", message, action}]）；经 `SysdGateway` 执行对应方法（`fail2ban.service`）；失败/超时/JobResult 非成功 → SEC_022（data.action）；成功读取 `GetUnit` → 写审计 `fail2ban_service_changed` → 返回。
   - 响应 data：`Fail2banServiceResult { action: "start"|"stop"|"restart"|"enable"|"disable", unit: {unitName:"fail2ban.service", activeState, subState, enabledState} }`。
   - 审计：成功 → `fail2ban_service_changed`；错误：SEC_002/003/004/018/022/AUTH/RATE_LIMITED。
   - JSON 示例：
     ```json
     // request
     { "confirmDanger": true }
     // response
     { "code": 0, "message": "ok", "data": { "action": "restart", "unit": { "unitName": "fail2ban.service", "activeState": "active", "subState": "running", "enabledState": "enabled" } } }
     ```

5. **GET /security/jail/get**
   - query：无。
   - 处理：平台 SEC_002；探测安装；未安装 → `{installed:false, jail:"sshd", params:null, managedFile:"/etc/fail2ban/jail.d/99-dougong-sshd.local", managedFileExists:false, generatedAt}`；已安装 → 读受管文件（不存在用默认基线；不可读 SEC_006）→ 组装 `params`（5 键）→ 返回。
   - 响应 data：`JailGetData { installed: boolean, jail: "sshd", params: JailParams|null, managedFile: string, managedFileExists: boolean, generatedAt }`；`JailParams {enabled, maxretry, findtime, bantime, ignoreip}`。
   - 审计：—；错误：SEC_002/006/AUTH/RATE_LIMITED。
   - JSON 示例：`{ "code": 0, "message": "ok", "data": { "installed": true, "jail": "sshd", "params": { "enabled": true, "maxretry": 5, "findtime": 600, "bantime": 3600, "ignoreip": ["127.0.0.1/8", "::1"] }, "managedFile": "/etc/fail2ban/jail.d/99-dougong-sshd.local", "managedFileExists": true, "generatedAt": "2026-12-26T08:00:00Z" } }`。

6. **POST /security/jail/update**
   - 请求体：`{params: {enabled?: boolean, maxretry?: number, findtime?: number, bantime?: number, ignoreip?: string[]}, confirmDanger?: boolean}`（`params` 非空对象，未知键 → SEC_001 fields）。
   - 校验顺序：字段（类型/范围/ignoreip 逐项 IP/CIDR → SEC_001 fields）→ 平台 SEC_002 → 互斥（scope="fail2ban"）SEC_003 → 已安装 SEC_018 → 确认（SEC_004 risks=[{code:"fail2ban_jail_update", message}]）→ 读取当前受管值/默认合并 → 渲染内容与原文件相同 → `changed=false` 返回（不写不重启不记审计）→ 备份 SEC_005 → 写受管文件 SEC_006 → `fail2ban-client -t` SEC_007 → RestartUnit SEC_008 → 状态读取（失败 `unit:null`）→ 审计 `fail2ban_jail_updated`。
   - 响应 data：`JailUpdateResult { changed: boolean, params: JailParams, backupFile: string|null, unit: {unitName, activeState, subState, enabledState}|null }`。
   - 审计：成功且 changed=true → `fail2ban_jail_updated`；错误：SEC_001/002/003/004/005/006/007/008/010/018/020/AUTH/RATE_LIMITED。
   - JSON 示例：
     ```json
     // request
     { "params": { "enabled": true, "maxretry": 5, "bantime": 3600, "ignoreip": ["127.0.0.1/8", "::1"] }, "confirmDanger": true }
     // response
     { "code": 0, "message": "ok", "data": { "changed": true, "params": { "enabled": true, "maxretry": 5, "findtime": 600, "bantime": 3600, "ignoreip": ["127.0.0.1/8", "::1"] }, "backupFile": "{面板数据目录}/security-backup/fail2ban/20261226-080000/99-dougong-sshd.local", "unit": { "unitName": "fail2ban.service", "activeState": "active", "subState": "running", "enabledState": "enabled" } } }
     ```

7. **GET /security/ban/list**
   - query：无。
   - 处理：平台 SEC_002；探测安装/运行（`GetUnit` activeState=active）；未安装/未运行 → 返回对应标志 + 空列表（不报错）；运行中 → `fail2ban-client status` + `status sshd`（`fail2ban-client status sshd` 解析失败 → SEC_020（data.reason），页面需要真实封禁列表；若仅其他 jail 计数读取失败 → 该 jail `bannedCount:null`，不阻断 sshd 列表返回）。
   - 响应 data：`Fail2banBanListData { installed: boolean, running: boolean, sshd: {name:"sshd", bannedIps: string[], bannedCount: number}, jails: [{name, enabled: boolean|null, bannedCount: number|null}], generatedAt }`。
   - 审计：—；错误：SEC_002/020/AUTH/RATE_LIMITED。
   - JSON 示例：`{ "code": 0, "message": "ok", "data": { "installed": true, "running": true, "sshd": { "name": "sshd", "bannedIps": ["203.0.113.10"], "bannedCount": 1 }, "jails": [ { "name": "sshd", "enabled": true, "bannedCount": 1 } ], "generatedAt": "2026-12-26T08:00:00Z" } }`。

8. **POST /security/ban/unban**
   - 请求体：`{ip: string, confirmDanger?: boolean}`；`ip` 必须为合法 IPv4/IPv6 字面量（禁止空格/前缀/主机名/掩码；否则 SEC_001 fields）。
   - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 互斥（scope="fail2ban"）SEC_003 → 已安装 SEC_018 → 运行中 SEC_019 → 确认（SEC_004 risks=[{code:"ban_unban", message, ip}]）→ 读取 sshd 封禁列表（命令/解析失败 SEC_020）→ IP 不在列表 SEC_021（data.ip）→ `fail2ban-client set sshd unbanip <ip>`（失败 SEC_020）→ 读取最新列表 → 审计 `fail2ban_ban_removed`。
   - 响应 data：`BanUnbanResult { ip: string, unbanned: true, bannedIps: string[] }`。
   - 审计：`fail2ban_ban_removed`；错误：SEC_001/002/003/004/018/019/020/021/AUTH/RATE_LIMITED。
   - JSON 示例：`// req { "ip": "203.0.113.10", "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "ip": "203.0.113.10", "unbanned": true, "bannedIps": [] } }`。

---

### 4.4 Linux 系统用户与权限（投影实体：system_user / system_group / sudoers_grant）

#### 4.4.1 领域模型

**表结构组合**：无表（零台账；`/etc/passwd`、`/etc/group`、`/etc/shadow`、`/etc/shells`、`/etc/sudoers.d/*` 为事实源；sudoers 写前备份落 `security-backup/sudoers/` 为存储载体非领域对象）。写操作均经本机命令参数数组（R-08），无 shell 拼接。

**system_user（Linux 系统用户）字段（列表 item / 详情）**：

| 字段 | 类型 | 可空 | 说明 |
|------|------|------|------|
| username | string | 否 | 登录名（`/etc/passwd` 第 1 列） |
| uid | number | 否 | UID（标识） |
| gid | number | 否 | 主组 GID |
| comment | string | 否 | GECOS 注释（无则空串） |
| home | string | 否 | 家目录 |
| shell | string | 否 | 登录 shell |
| isRegular | boolean | 否 | 普通登录用户：`1000 <= uid < 65534`（`SECURITY_REGULAR_UID_MIN` / `MAX_EXCLUSIVE`） |
| isProtected | boolean | 否 | `!isRegular`（root UID 0 / 系统账号 UID 1~999、65534）：用户/组/公钥写操作受保护（SEC_024） |
| locked | boolean | 是 | `/etc/shadow` 口令字段以 `!` 或 `*` 开头；shadow 不可读 → null |
| passwordSet | boolean | 是 | 口令字段包含 `$`（已设哈希，含 `!$6$…` 锁定态）；shadow 不可读 → null |
| emptyPassword | boolean | 是 | 口令字段为空串（空口令账号）；shadow 不可读 → null |

- 详情附加字段：`groups: [{name, gid, primary: boolean}]`（主组 + `/etc/group` 附加组，gid 升序、主组在前）；`sudoSources: [{fileName, managed, nopasswd, commandsAll, commands: string[]}]`（由 §4.4 sudoers 只读解析按用户或所属组主体匹配；解析失败该文件不出现；`commandsAll=true` 表示 ALL）；`sshKeys: {count, keys:[{type, fingerprint, comment, line?}]}|null`（复用 §4.2 公钥只读摘要，不可用/非可管理用户 → null）；`sessions: [{tty: string|null, from: string, loginAt: string|null}]|null`（`who` 解析尽力而为；无会话=[]；命令失败 null）；`lastLogin: string|null`（`lastlog` 解析尽力而为）；`generatedAt`。**绝不返回 `/etc/shadow` 哈希原文。**
- 查询 `user` 解析：全数字字符串按 UID 解析，否则按用户名；不存在 SEC_023。

**system_group（Linux 系统用户组）字段**：`name`、`gid`（标识）、`members: string[]`（升序）、`isSystem: boolean`（`gid < 1000`；`SECURITY_REGULAR_GID_MIN`）、`primaryOf: string[]`（以该组为主组的用户名，升序）。只读列表支持 `keyword` 按组名/成员名子串过滤（不区分大小写，D3 实现口径）；写操作仅非系统组。

**sudoers_grant（sudo 授权项）字段**：`fileName`（标识；`/etc/sudoers.d/<fileName>`）、`managed`（首行精确 `# dougong: managed sudoers`）、`mode`（如 `"0440"` 或 null）、`owner`（如 `"root:root"` 或 null）、`grants: SudoGrant[]|null`、`parseError: string|null`；`SudoGrant {principalType:"user"|"group", principal, nopasswd: boolean, commandsAll: boolean, commands: string[]}`。
- **面板管理文件命名与渲染**（D-13）：fileName = `dougong-user-<principal>`（principalType=user）或 `dougong-group-<principal>`（principalType=group）；principal 名须匹配 `^[a-z][a-z0-9_-]{0,31}$`（否则 SEC_034）且真实存在（用户查 `/etc/passwd`，组查 `/etc/group`，系统组亦可作授权主体；不存在 SEC_034）；命令：`commands "ALL"` 或数组 1~16 条（`SECURITY_SUDOERS_MAX_COMMANDS`），每条须以 `/` 开头并匹配 `^[A-Za-z0-9_./+@:=-]+$`（不允许空白/逗号/`#`/换行）；渲染模板：
  ```text
  # dougong: managed sudoers
  alice ALL=(ALL) NOPASSWD: /usr/bin/apt-get, /usr/bin/systemctl
  %devops ALL=(ALL) /usr/bin/journalctl
  ```
  `principal` 为 group 时前缀 `%`；`commandsAll=true` 时命令段为 `ALL`；`nopasswd=false` 时省略 `NOPASSWD: `。
- **写回链（save）**：字段校验（SEC_001）→ 平台 SEC_002 → 写互斥（scope="sudoers"）SEC_003 → 主体存在/名字规则 SEC_034 → 确认 SEC_004 risks=[{code:"sudo_grant_save", message, fileName}] → 目标文件检查（存在且非 managed → SEC_032；/etc/sudoers.d 不存在/不可写 → SEC_032 data.reason=dir_unavailable）→ 渲染内容与原文件完全相同（更新）→ `changed=false` 幂等返回（不写不校验不记审计）→ 备份（存在才备份，SEC_005）→ 临时文件同目录 0600（`<fileName>.dougong.tmp`）→ `visudo -cf <临时文件>`（参数数组，超时 10s）→ 失败：删除临时文件，正式文件未动 → SEC_007（data.target="sudoers"）→ 原子 rename 替换 → `visudo -c`（全量校验 `/etc/sudoers` 含 include，超时 10s）→ 失败：恢复备份（新建则删除目标文件）→ 尽力再 `visudo -c` → 恢复失败 SEC_010 否则 SEC_007（data.target="sudoers"）→ 成功写审计 `sudo_grant_created`（新建）或 `sudo_grant_updated`（更新）。
- **写回链（delete）**：字段（fileName 须匹配 `^[a-z][a-z0-9_-]{0,31}$` 且不得含 `/`/`..`；否则 SEC_001）→ 平台 SEC_002 → 互斥 SEC_003 → 文件存在 SEC_033 → managed 校验 SEC_032 → 确认 SEC_004 → 备份 SEC_005 → 删除文件 → `visudo -c` 全量校验 → 失败恢复备份并重校验（SEC_007 / 恢复失败 SEC_010）→ 成功审计 `sudo_grant_deleted`。**不编辑 `/etc/sudoers` 主文件**；外部维护文件仅只读展示。

**用户/组命令规则（D-12/D-13）**：创建用户 `useradd`（参数数组：`-m`/`-M`、`-s <shell>`、指定主组 `-g <group>` 或默认 `-U` 建同名用户组、附加组 `-G <g1,g2>`；D3 实现按发行版核对；`LC_ALL=C` 环境注入；超时 10s）；校验 username `^[a-z_][a-z0-9_-]{0,31}$` 且不与现有用户/组同名（SEC_025；组同名冲突同码）；shell ∈ `/etc/shells`（SEC_026）；`primaryGroup` 存在 SEC_027 且 GID ≥ 1000 SEC_028；`groups` 去重 ≤16 每条存在 SEC_027 且 GID ≥ 1000 SEC_028；删除 `userdel <username>` / `userdel -r <username>`（仅普通用户；活动会话仅提示 risk，不硬拒）；锁定/解锁 `usermod -L` / `usermod -U`（仅普通用户；已满足 → changed=false 幂等）；密码重置 `chpasswd` 标准输入 `username:newPassword\n`（不经 argv/env；不落日志/审计/库/前端存储；错误摘要脱敏不含密码）；组创建 `groupadd <groupName>` 后校验新组 GID ≥ 1000（否则尽力 `groupdel` 回滚并 SEC_031 reason=system_gid_allocated）；组删除 `groupdel <groupName>`；成员 `gpasswd -a <user> <group>` / `gpasswd -d <user> <group>`（移除主组成员 → SEC_030 reason=primary_group，不执行）。全部命令失败映射 SEC_031（data.command、data.reason 脱敏首行摘要）。写互斥 scope：用户/组写统一 `scope="account"`（或按 D3 实现用户/组互斥锁；接口契约以 SEC_003 表示）。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-18 | **系统账号保护**：root（UID 0）与系统账号（UID 1~999、65534）不可删除/锁定/解锁/重置密码/调整组/作为公钥管理对象；用户写操作仅普通登录用户（UID 1000~65533） | 对象校验先于确认 → SEC_024（data.user/reason） |
| I-19 | **用户组边界**：写操作仅非系统组（GID ≥ 1000）；系统组只读；删除要求无成员且非任何用户主组（SEC_030）；成员增删限普通用户（SEC_024）与非系统组（SEC_028）；移除主组成员拒绝（SEC_030） | 写接口前置校验 |
| I-20 | **密码敏感零落库零回显**：密码仅内存态传入 `chpasswd` 标准输入（不进 argv/env）；不回显、不落日志/审计 detail/数据库/前端持久化；错误消息与 stderr 摘要脱敏不含密码；审计 `system_user_password_reset` 仅用户名与结果 | 请求/响应 DTO 无密码回读字段；日志脱敏器；`data.fields` 只报字段名与规则 |
| I-21 | **sudoers 双校验与回滚**：写操作仅面板管理文件（`dougong-user-*` / `dougong-group-*` + 首行标记；外部文件 SEC_032）；先 `visudo -cf <临时文件>` 后原子替换再 `visudo -c` 全量校验；任一步失败恢复原文件并尽力重校验（SEC_007/010）；不编辑 `/etc/sudoers` | 写回链顺序执行；目标文件前置校验 |
| I-22 | **账号/组写操作幂等与互斥**：锁定/解锁/成员增删/保存 sudo 授权内容相同 → changed=false（不执行命令、不写审计）；同一时刻仅一个账号/组写操作（SEC_003 scope="account"）或 sudoers 写操作（SEC_003 scope="sudoers"） | 服务层比较当前状态/渲染内容；进程内互斥锁 |

**领域服务**：SystemUserService（账号文件读取与派生布尔 / 用户写操作与命令映射 / 密码 stdin 注入与脱敏；FR-10~12）、SystemGroupService（组实况 / 组与成员写操作；FR-13）、SudoersService（sudoers.d 只读解析 / 渲染 / `visudo -cf` + `visudo -c` 写回链 / 备份；FR-14）；依赖 `AuditService.Record`（B.1）；编译期常量见 §3.4（`SECURITY_REGULAR_*` / `SECURITY_PASSWORD_*` / `SECURITY_SUDOERS_*` / `SECURITY_CMD_TIMEOUT`）。

#### 4.4.2 接口设计

**接口清单（15 个：读 4 + 写 11）**：

| 接口 | 方法 | 权限键 | 对应 FR |
|------|------|--------|---------|
| /security/user/list | GET | security.view | FR-10 |
| /security/user/detail | GET | security.view | FR-10 |
| /security/user/create | POST | security.manage | FR-11 |
| /security/user/delete | POST | security.manage | FR-11 |
| /security/user/lock | POST | security.manage | FR-12 |
| /security/user/unlock | POST | security.manage | FR-12 |
| /security/user/reset-password | POST | security.manage | FR-12 |
| /security/group/list | GET | security.view | FR-13 |
| /security/group/create | POST | security.manage | FR-13 |
| /security/group/delete | POST | security.manage | FR-13 |
| /security/group/add-member | POST | security.manage | FR-13 |
| /security/group/remove-member | POST | security.manage | FR-13 |
| /security/sudo/list | GET | security.view | FR-14 |
| /security/sudo/save | POST | security.manage | FR-14 |
| /security/sudo/delete | POST | security.manage | FR-14 |

**跨接口复用规则**：
- **用户对象解析统一**：`user/detail`、`user/delete`、`user/lock`、`user/unlock`、`user/reset-password`、`ssh-key/*` 共用用户存在/范围校验（SEC_023 / SEC_024）；`user/create` 共用用户名/shell/组校验。
- **写接口前置统一**：字段（SEC_001）→ 平台（SEC_002）→ 互斥（SEC_003）→ 对象存在/保护（SEC_023/024/027/028/032/033/034）→ 确认（SEC_004）→ 幂等判定（changed=false 直接成功）→ 执行（命令失败 SEC_031 / 校验回滚 SEC_007/010）→ 审计。
- **DTO 可空统一**：shadow 派生字段不可读时显式 `null`；未发现字段 null；数组始终 `[]`；密码永不出现。

1. **GET /security/user/list**
   - query：`{keyword?: string（≤64 字符）, filter?: "all"|"regular"|"system"|"locked"（默认 all）, page?: number（默认 1）, pageSize?: number（默认 20，1~100）}`；非法 → SEC_001 fields。
   - 处理：平台 SEC_002；读 `/etc/passwd`（失败 SEC_006）、`/etc/shadow`（失败 → `shadowAvailable=false`，派生布尔 null）、`/etc/group`；按 UID 升序；keyword 按用户名/uid 字符串/注释子串（不区分大小写）过滤；filter：all / regular（isRegular）/ system（!isRegular）/ locked（locked===true；shadow 不可读时无匹配）；分页返回。
   - 响应 data：`SecurityUserListData { items: SecurityUserItem[], total, page, pageSize, shadowAvailable: boolean, generatedAt }`。
   - 审计：—；错误：SEC_001/002/006/AUTH/RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "items": [ { "username": "root", "uid": 0, "gid": 0, "comment": "root", "home": "/root", "shell": "/bin/bash", "isRegular": false, "isProtected": true, "locked": false, "passwordSet": true, "emptyPassword": false } ], "total": 1, "page": 1, "pageSize": 20, "shadowAvailable": true, "generatedAt": "2026-12-26T08:00:00Z" } }
     ```

2. **GET /security/user/detail**
   - query：`{user: string}`（必填非空；全数字按 UID，否则用户名；缺失/非法 SEC_001；不存在 SEC_023）。
   - 处理：平台 SEC_002；读 passwd/group/shadow/shells；组装用户详情附加 `groups`、`sudoSources`（读 `/etc/sudoers.d` 只读解析，失败不阻断该项，字段为空数组）、`sshKeys`（复用公钥只读摘要；用户不在公钥可管理范围或读取失败 → `null`）、`sessions`（`who`，失败 null）、`lastLogin`（`lastlog`，失败 null）。
   - 响应 data：`SecurityUserDetail`（列表字段 + `groups`、`sudoSources`、`sshKeys`、`sessions`、`lastLogin`、`generatedAt`）。
   - 审计：—；错误：SEC_001/002/006/023/AUTH/RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "username": "alice", "uid": 1001, "gid": 1001, "comment": "", "home": "/home/alice", "shell": "/bin/bash",
       "isRegular": true, "isProtected": false, "locked": false, "passwordSet": true, "emptyPassword": false,
       "groups": [ { "name": "alice", "gid": 1001, "primary": true }, { "name": "devops", "gid": 1002, "primary": false } ],
       "sudoSources": [ { "fileName": "dougong-user-alice", "managed": true, "nopasswd": true, "commandsAll": false, "commands": ["/usr/bin/systemctl"] } ],
       "sshKeys": { "count": 1, "keys": [ { "type": "ssh-ed25519", "fingerprint": "SHA256:uNiVztksCsDhcc0u9e8BujQXVUpKZIDTMczCvj3tD2s", "comment": "alice@example.com" } ] },
       "sessions": [ { "tty": "pts/0", "from": "203.0.113.10", "loginAt": "2026-12-26T07:30:00Z" } ], "lastLogin": "2026-12-26T07:30:00Z", "generatedAt": "2026-12-26T08:00:00Z" } }
     ```

3. **POST /security/user/create**
   - 请求体：`{username: string, createHome?: boolean（默认 true）, shell: string, primaryGroup?: string|null, groups?: string[], confirmDanger?: boolean}`。
   - 校验顺序：字段（username 正则、shell 非空、groups 去重 ≤16、可选 primaryGroup）→ SEC_001；平台 SEC_002；互斥（scope="account"）SEC_003；用户名/同名组冲突 SEC_025；shell ∈ /etc/shells SEC_026；primaryGroup 存在 SEC_027 且 GID≥1000 SEC_028；groups 每项存在 SEC_027 且 GID≥1000 SEC_028；确认 SEC_004（risks=[{code:"user_create", message}]）；执行 `useradd`（失败 SEC_031 data.command="useradd"）；成功读取新用户详情 → 审计 `system_user_created`。
   - 响应 data：`{user: SecurityUserDetail}`。
   - 审计：`system_user_created`；错误：SEC_001/002/003/004/025/026/027/028/031/AUTH/RATE_LIMITED。
   - JSON 示例：`// req { "username": "alice", "createHome": true, "shell": "/bin/bash", "primaryGroup": null, "groups": ["devops"], "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "user": { "username": "alice", "uid": 1001, "gid": 1001, "...": "…" } } }`（完整 user 形状同 user/detail）。

4. **POST /security/user/delete**
   - 请求体：`{username: string, removeHome?: boolean（默认 false）, confirmDanger?: boolean, confirmRemoveHome?: boolean}`。
   - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 互斥 SEC_003 → 用户存在 SEC_023 → 普通用户 SEC_024 → 确认 SEC_004（risks 基础 `{code:"user_delete", username}`；读取当前会话有则追加 `{code:"active_sessions", message, count}`；`removeHome=true` 且 `confirmRemoveHome!=true` 时 `data.needRemoveHomeConfirm=true` 且 risks 追加 `{code:"remove_home"}`）→ 执行 `userdel`（removeHome=false）或 `userdel -r`（removeHome=true）；失败 SEC_031 → 审计 `system_user_deleted`。
   - 响应 data：`{username, uid, deleted: true, homeRemoved: boolean}`。
   - 审计：`system_user_deleted`；错误：SEC_001/002/003/004/023/024/031/AUTH/RATE_LIMITED。
   - JSON 示例：`// req { "username": "alice", "removeHome": false, "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "username": "alice", "uid": 1001, "deleted": true, "homeRemoved": false } }`。

5. **POST /security/user/lock** / **6. POST /security/user/unlock**（共用形状）
   - 请求体：`{username: string, confirmDanger?: boolean}`。
   - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 互斥 SEC_003 → 用户存在 SEC_023 → 普通用户 SEC_024 → 确认 SEC_004（risks=[{code:"user_lock"|"user_unlock", message, username}]）→ 读 shadow 锁定状态（不可读 SEC_006 data.reason=shadow_unavailable）→ 已满足（lock 且 locked=true / unlock 且 locked=false）→ `{username, locked:<目标>, changed:false}` 返回（不执行命令不记审计）→ 执行 `usermod -L`（lock）/ `usermod -U`（unlock）；失败 SEC_031（data.command="usermod"）→ 审计 `system_user_locked` / `system_user_unlocked` → 返回 changed=true。
   - 响应 data：`{username, locked: boolean, changed: boolean}`。
   - 审计：success 且 changed=true → 对应动作码；错误：SEC_001/002/003/004/006/023/024/031/AUTH/RATE_LIMITED。
   - JSON 示例：`// req { "username": "alice", "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "username": "alice", "locked": true, "changed": true } }`。

7. **POST /security/user/reset-password**
   - 请求体：`{username: string, newPassword: string, confirmDanger?: boolean}`（**请求体仅服务端内存态处理，不落日志/审计/库**）。
   - 校验顺序：字段（username 非空；newPassword 长度 8~128 字符（UTF-8 码点）、不含 `\r`/`\n`/NUL、非全空白；否则 SEC_001 fields=[{field:"newPassword", message}]，消息不回显密码）→ 平台 SEC_002 → 互斥 SEC_003 → 用户存在 SEC_023 → 普通用户 SEC_024 → 确认 SEC_004（risks=[{code:"user_reset_password", message, username}]；**risks 不含密码**）→ 执行 `chpasswd` 标准输入（失败 SEC_031 data.command="chpasswd"，reason 脱敏不含密码）→ 审计 `system_user_password_reset` → 返回。
   - 响应 data：`{username, passwordReset: true}`。
   - 审计：`system_user_password_reset`（detail 仅 username、result；**绝不含密码**）；错误：SEC_001/002/003/004/023/024/031/AUTH/RATE_LIMITED。
   - JSON 示例：`// req { "username": "alice", "newPassword": "<8-128字符>", "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "username": "alice", "passwordReset": true } }`。

8. **GET /security/group/list**
   - query：`{keyword?: string（≤64 字符）}`；非法 SEC_001。
   - 处理：平台 SEC_002；读 `/etc/group` 与 `/etc/passwd`（主组映射）；按 GID 升序；keyword 按组名/成员名子串过滤；返回全部条目并给 `total`（不分页、不截断；与用户列表分页不同，组列表当前契约不分页；后续分页需求由契约变更引入 query）。
   - 响应 data：`SecurityGroupListData { items: SecurityGroupItem[], total, generatedAt }`；`SecurityGroupItem {name, gid, members, isSystem, primaryOf}`。
   - 审计：—；错误：SEC_001/002/006/AUTH/RATE_LIMITED。
   - JSON 示例：`{ "code": 0, "message": "ok", "data": { "items": [ { "name": "devops", "gid": 1002, "members": ["alice"], "isSystem": false, "primaryOf": [] } ], "total": 1, "generatedAt": "2026-12-26T08:00:00Z" } }`。

9. **POST /security/group/create**
   - 请求体：`{groupName: string, confirmDanger?: boolean}`；组名校验 `^[a-z_][a-z0-9_-]{0,31}$`。
   - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 互斥 SEC_003 → 已存在（组或同名用户）SEC_029 → 确认 SEC_004（risks=[{code:"group_create", message, groupName}]）→ `groupadd <groupName>`（失败 SEC_031）→ 校验新组 GID ≥ 1000（否则尽力 `groupdel` 回滚，SEC_031 data.reason=system_gid_allocated）→ 审计 `system_group_created`。
   - 响应 data：`{group: SecurityGroupItem}`。
   - 审计：`system_group_created`；错误：SEC_001/002/003/004/029/031/AUTH/RATE_LIMITED。
   - JSON 示例：`// req { "groupName": "devops", "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "group": { "name": "devops", "gid": 1002, "members": [], "isSystem": false, "primaryOf": [] } } }`。

10. **POST /security/group/delete**
    - 请求体：`{groupName: string, confirmDanger?: boolean}`。
    - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 互斥 SEC_003 → 组存在 SEC_027 → GID≥1000 SEC_028 → 无成员且非任何用户主组 SEC_030（data.reason=not_empty / primary_group）→ 确认 SEC_004 → `groupdel <groupName>`（失败 SEC_031）→ 审计 `system_group_deleted`。
    - 响应 data：`{groupName, deleted: true}`。
    - 审计：`system_group_deleted`；错误：SEC_001/002/003/004/027/028/030/031/AUTH/RATE_LIMITED。
    - JSON 示例：`// req { "groupName": "devops", "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "groupName": "devops", "deleted": true } }`。

11. **POST /security/group/add-member** / **12. POST /security/group/remove-member**（共用形状）
    - 请求体：`{groupName: string, username: string, confirmDanger?: boolean}`。
    - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 互斥 SEC_003 → 组存在 SEC_027 → 组非系统组 SEC_028 → 用户存在 SEC_023 → 普通用户 SEC_024 → 确认 SEC_004（risks=[{code:"group_member_add"|"group_member_remove", message, groupName, username}]）→ 成员状态判定：add 已是成员 / remove 非成员 → 返回 `{groupName, username, changed:false}`（不执行不记审计）；remove 且该组为用户主组 → SEC_030（data.reason=primary_group；不执行）；执行 `gpasswd -a` / `gpasswd -d`（失败 SEC_031）→ 审计 `system_group_member_added` / `system_group_member_removed` → 返回 changed=true。
    - 响应 data：`{groupName, username, changed: boolean}`。
    - 审计：成功且 changed=true → 对应动作码；错误：SEC_001/002/003/004/023/024/027/028/030/031/AUTH/RATE_LIMITED。
    - JSON 示例：`// req { "groupName": "devops", "username": "alice", "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "groupName": "devops", "username": "alice", "changed": true } }`。

13. **GET /security/sudo/list**
    - query：无。
    - 处理：平台 SEC_002；读 `/etc/sudoers.d`（不存在 → `dirAvailable=false, items:[]`；目录不可读 → SEC_006）；按文件名升序读取普通文件（符号链接、子目录等非常规文件不列出）；每文件 ≤65536 字节（超限文件 `parseError="file_too_large"`、`grants=null`）；`managed` 判定读取首行是否精确为 `# dougong: managed sudoers`；解析授权行（跳过空行与 `#` 注释行；`Defaults` 等非授权行忽略；无法解析的授权行记录为 `parseError` 说明文本，`grants` 保留成功解析项，全部失败则 `grants=null`）；`mode`/`owner` 读取文件属性（失败为 null）。
    - 响应 data：`SudoListData { dirAvailable: boolean, items: [{fileName, managed, mode: string|null, owner: string|null, grants: SudoGrant[]|null, parseError: string|null}], generatedAt }`。
    - 审计：—；错误：SEC_002/006/AUTH/RATE_LIMITED。
    - JSON 示例：
      ```json
      { "code": 0, "message": "ok", "data": { "dirAvailable": true, "items": [ { "fileName": "dougong-user-alice", "managed": true, "mode": "0440", "owner": "root:root",
        "grants": [ { "principalType": "user", "principal": "alice", "nopasswd": true, "commandsAll": false, "commands": ["/usr/bin/systemctl"] } ], "parseError": null },
        { "fileName": "legacy-ops", "managed": false, "mode": "0440", "owner": "root:root", "grants": [ { "principalType": "group", "principal": "ops", "nopasswd": false, "commandsAll": true, "commands": [] } ], "parseError": null } ], "generatedAt": "2026-12-26T08:00:00Z" } }
      ```

14. **POST /security/sudo/save**
    - 请求体：`{principalType: "user"|"group", principal: string, commands: "ALL"|string[], nopasswd: boolean, confirmDanger?: boolean}`。
    - 校验顺序：字段（principalType ∈ user/group；principal 匹配 `^[a-z][a-z0-9_-]{0,31}$`（格式错误 SEC_001 fields）；commands 为 "ALL" 或 1~16 条合法绝对路径命令（SEC_001 fields，data.reason=invalid_commands）；nopasswd 布尔）→ 平台 SEC_002 → 互斥 SEC_003 → 主体存在（用户或组）SEC_034 → 目标文件名推导 → 确认 SEC_004（risks=[{code:"sudo_grant_save", message, fileName}]）→ /etc/sudoers.d 存在且可写（否则 SEC_032 data.reason=dir_unavailable）→ 目标文件若存在须 managed（否则 SEC_032）→ 渲染内容与原文件相同（更新）→ `{fileName, created:false, changed:false, file}` 幂等返回 → 写回链（I-21）→ 审计 `sudo_grant_created` / `sudo_grant_updated` → 返回。
    - 响应 data：`SudoSaveResult { fileName, created: boolean, changed: boolean, file: SudoFileItem }`。
    - 审计：success 且 changed=true → `sudo_grant_created`（新建）/ `sudo_grant_updated`；错误：SEC_001/002/003/004/005/006/007/010/032/034/AUTH/RATE_LIMITED。
    - JSON 示例：
      ```json
      // request
      { "principalType": "user", "principal": "alice", "commands": ["/usr/bin/systemctl"], "nopasswd": true, "confirmDanger": true }
      // response
      { "code": 0, "message": "ok", "data": { "fileName": "dougong-user-alice", "created": true, "changed": true,
        "file": { "fileName": "dougong-user-alice", "managed": true, "mode": "0440", "owner": "root:root", "grants": [ { "principalType": "user", "principal": "alice", "nopasswd": true, "commandsAll": false, "commands": ["/usr/bin/systemctl"] } ], "parseError": null } } }
      ```

15. **POST /security/sudo/delete**
    - 请求体：`{fileName: string, confirmDanger?: boolean}`；`fileName` 须匹配 `^[a-z][a-z0-9_-]{0,31}$`（不含 `/`、`..`、点号）否则 SEC_001 fields。
    - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 互斥 SEC_003 → 文件存在 SEC_033 → managed 校验 SEC_032 → 确认 SEC_004（risks=[{code:"sudo_grant_delete", message, fileName}]）→ 写回链删除（I-21）→ 审计 `sudo_grant_deleted`。
    - 响应 data：`{fileName, deleted: true}`。
    - 审计：`sudo_grant_deleted`；错误：SEC_001/002/003/004/005/006/007/010/032/033/AUTH/RATE_LIMITED。
    - JSON 示例：`// req { "fileName": "dougong-user-alice", "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "fileName": "dougong-user-alice", "deleted": true } }`。

---

### 4.5 安全基线巡检（投影实体：security_check_item）

#### 4.5.1 领域模型

**表结构组合**：无表（实时只读扫描投影，每次请求重算；零台账不落库、不缓存、不定时、无历史；不修改系统）。

**巡检项清单（12 项，常量 `SECURITY_CHECK_IDS`；id 与 `name` 由服务端权威下发）**：

| # | id | name | 只读判定口径（证据来源） | 状态映射 | fixable / fixAction |
|---|----|------|------------------------|---------|---------------------|
| 1 | `empty_password` | 空口令账号 | 解析 `/etc/shadow`：存在可登录账号（含 root）口令字段为空 | 存在 → `risk`；无 → `pass`；不可读 → `unknown` | false / null |
| 2 | `uid_zero_extra` | 多余 UID 0 账号 | `/etc/passwd` 中 UID=0 且用户名 ≠ root 的账号 | 存在 → `risk`；无 → `pass` | false / null |
| 3 | `root_ssh_login` | root SSH 登录 | `sshd -T` PermitRootLogin 生效值（FR-03 同源） | `yes` → `risk`；`no` / `prohibit-password` / `forced-commands-only` → `pass`；sshd 不可用 → `unknown` | true / `set_permit_root_login` |
| 4 | `password_auth_enabled` | SSH 密码登录 | `sshd -T` PasswordAuthentication 生效值（证据附是否存在可用公钥） | `yes` → `risk`；`no` → `pass`；不可用 → `unknown` | true / `disable_password_auth` |
| 5 | `permit_empty_passwords` | SSH 允许空口令 | `sshd -T` PermitEmptyPasswords 生效值 | `yes` → `risk`；`no` → `pass`；不可用 → `unknown` | true / `disable_empty_passwords` |
| 6 | `max_auth_tries` | SSH 最大认证尝试次数 | `sshd -T` MaxAuthTries 生效值 | `> 6` → `info`（建议 ≤6）；`≤ 6` → `pass`；不可用 → `unknown` | false / null |
| 7 | `ssh_port` | SSH 端口 | `sshd -T` Port 生效值 | `22` → `info`（建议评估非默认端口）；≠22 → `pass`；不可用 → `unknown` | false / null |
| 8 | `open_ports_firewall` | 开放端口与防火墙对照 | firewall 只读 OHS `ListenPortComparison`（B.3）；防火墙未启用或存在未受放行保护的公网监听端口（含 SSH 端口未放行） | 存在暴露 → `risk`；全部受保护 → `pass`；无后端/调用失败 → `info` / `unknown` | false / null |
| 9 | `security_updates` | 待更新安全补丁 | 安全更新数量（§4.6.1 口径，只读本机索引，不刷新） | `> 0` → `risk`（证据附数量）；`= 0` → `pass`；查询失败 → `unknown` | false / null |
| 10 | `selinux_apparmor` | SELinux/AppArmor 状态 | `getenforce` / AppArmor 启用状态（尽力而为） | SELinux Enforcing 或 AppArmor 启用 → `pass`；SELinux Permissive 或 AppArmor complain → `info`；SELinux Disabled 或 AppArmor 未启用 → `risk`；无法检测 → `unknown` | false / null |
| 11 | `fail2ban_status` | fail2ban 登录防护 | fail2ban 安装态、运行态、sshd jail `enabled`（FR-09 同源） | 已装且运行且 sshd jail 启用 → `pass`；已装但 sshd jail 未启用或服务未运行 → `risk`；未装 → `risk`（证据附安装指引） | **仅已安装时 true** / `enable_fail2ban_sshd_jail`；未安装 false / null |
| 12 | `authorized_keys_permission` | 公钥目录与文件权限 | §4.2 可管理用户（root + UID 1000~65533）中存在 `.ssh` 或 `authorized_keys` 的路径：权限非 700/600、属主不符或存在符号链接 | 发现不合规 → `risk`（证据列出用户与问题）；全部合规或无文件 → `pass`；读取失败 → `unknown` | true / `fix_authorized_keys_permission`（符号链接不自动修，标 manual） |

- **扫描纪律（I-23）**：单依赖超时 `SECURITY_SCAN_ITEM_TIMEOUT=5s`，整体超时 `SECURITY_SCAN_TOTAL_TIMEOUT=30s`（超时项 `unknown` + reason）；各项独立，单项失败不阻断其他项；汇总 `summary = {risk, info, pass, unknown}` 计数之和 = 12；可重复扫描（幂等投影，结果随实况变化）；不写审计；平台不支持 → SEC_002（不返回全 pass）。
- **修复规则（I-24）**：`check/fix` 只接受 `fixable=true` 且 ∈ `SECURITY_CHECK_FIXABLE_IDS` 的项；逐项复用 §4.2/§4.3 写回管线：`root_ssh_login` → 调 `ssh/update` 写 `{permitRootLogin:"prohibit-password"}`；`password_auth_enabled` → 写 `{passwordAuthentication:false}`（无可用公钥时需 `acknowledgeNoKeys=true`，否则 SEC_004 data.needNoKeysAck）；`permit_empty_passwords` → 写 `{permitEmptyPasswords:false}`；`fail2ban_status` → 若未安装该项当前 fixable=false → SEC_035；已安装 → 调 `jail/update` 写 `{enabled:true}`，若 `GetUnit("fail2ban.service").activeState != "active"` 则 `SysdGateway.StartUnit("fail2ban.service")`（失败记该项 failed）；`authorized_keys_permission` → 调公钥权限修正（符号链接跳过 → `manual`）；单项失败/回滚不阻断其他项；全部完成后自动重新扫描并在响应返回最新 `scan`；写审计 `security_check_fixed`（一次请求一次，detail 逐项结果摘要脱敏）。
- **fixAction 常量（5 项）**：`set_permit_root_login`、`disable_password_auth`、`disable_empty_passwords`、`enable_fail2ban_sshd_jail`、`fix_authorized_keys_permission`（编译期常量，非枚举池；`fixable=false` 时 `fixAction=null`）。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-23 | **巡检只读、不落库、不定时、如实降级**：扫描不修改任何系统状态/配置/文件；不写 SQLite、不缓存、无历史；依赖缺失/超时 → `unknown` + reason（不伪造 pass） | 扫描仅调用只读端口/命令；无写路径 |
| I-24 | **一键修复范围与如实性**：仅接受可修复集合且当前 fixable=true 的项；每项复用对应写回管线（备份→校验→失败回滚→reload）；单项失败/回滚如实记录（`rolledBack:true` + message），不阻断其他项；完成后必须复扫并返回最新结果 | 请求项校验 SEC_035/SEC_001；逐项执行结果表；`security_check_fixed` 审计 |
| I-25 | **确认与幂等**：`check/fix` 须 `confirmDanger=true`（SEC_004 risks 列出所选修复项与影响）；已满足项 → `result:"skipped"`（不执行写回、不产生变更）；空 `items` → SEC_001 | 服务层前置校验；修复前后比较 |

**领域服务**：SecurityCheckService（12 项只读检查器与超时控制 / 汇总 / 扫描投影组装；FR-15）、CheckFixService（可修复项校验 / 逐项复用 SSH 与 fail2ban 写回服务 / 复扫与结果汇总；FR-16）；依赖 SSH 与 fail2ban 写回服务（模块内）、`FirewallAllowanceGateway`（B.3）、`SystemPackageGateway`（B.5）、`AuditService.Record`（B.1）；编译期常量见 §3.4（`SECURITY_CHECK_IDS` / `SECURITY_CHECK_FIXABLE_IDS` / `SECURITY_SCAN_*`）。

#### 4.5.2 接口设计

**接口清单（2 个：读 1 + 写 1）**：

| 接口 | 方法 | 权限键 | 对应 FR |
|------|------|--------|---------|
| /security/check/scan | GET | security.view | FR-15 |
| /security/check/fix | POST | security.manage | FR-16 |

1. **GET /security/check/scan**
   - query：无。
   - 处理：平台 SEC_002；按 §4.5.1 12 项检查并行/顺序执行（单依赖超时 5s；整体 30s 上限；超时/失败项 `unknown` + reason）；组装 `items` 与 `summary`、`scannedAt`；不写审计、不落库。
   - 响应 data：`SecurityCheckScanData { items: SecurityCheckItem[], summary: {risk, info, pass, unknown}, scannedAt }`；`SecurityCheckItem { id, name, status: security_check_status, evidence: string, suggestion: string, fixable: boolean, fixAction: string|null, reason: string|null }`。
   - 审计：—；错误：SEC_002/AUTH_001/002/008/RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "items": [ { "id": "empty_password", "name": "空口令账号", "status": "pass", "evidence": "未发现空口令账号", "suggestion": "保持", "fixable": false, "fixAction": null, "reason": null },
       { "id": "root_ssh_login", "name": "root SSH 登录", "status": "risk", "evidence": "PermitRootLogin=yes", "suggestion": "建议设置为 prohibit-password（仅允许密钥登录）", "fixable": true, "fixAction": "set_permit_root_login", "reason": null } ],
       "summary": { "risk": 1, "info": 0, "pass": 11, "unknown": 0 }, "scannedAt": "2026-12-26T08:00:00Z" } }
     ```

2. **POST /security/check/fix**
   - 请求体：`{items: string[], confirmDanger?: boolean, acknowledgeNoKeys?: boolean}`（`items` 非空数组，元素须在 `SECURITY_CHECK_IDS` 内，去重；未知项 → SEC_001 fields；空数组 → SEC_001）。
   - 校验顺序：字段 SEC_001 → 平台 SEC_002 → 先执行一次实时巡检（§4.5.1）→ 请求项校验：任一项不在 `SECURITY_CHECK_FIXABLE_IDS` 或当前 `fixable=false` → SEC_035（data.items:[{id, reason:"not_fixable"|"unknown"}]；整体拒绝，不执行）→ 确认 SEC_004（risks: 每个所选可修复项 `{code:"check_fix:<id>", message}` 与影响；若含 `password_auth_enabled` 且当前无可用公钥且 `acknowledgeNoKeys!=true` → `data.needNoKeysAck=true`，阻塞）→ 写互斥（scope="ssh"/"fail2ban"/"ssh-key" 按项获取；与并发写冲突 SEC_003）→ 逐项执行（I-24；已满足当前状态 → `skipped`；单项写回失败 → `failed` + `rolledBack` 标记，继续其他项）→ 复扫（同 scan 逻辑）→ 写审计 `security_check_fixed` → 返回。
   - 响应 data：`CheckFixResult { results: [{id, result: security_check_fix_result, message: string, rolledBack: boolean}], scan: SecurityCheckScanData }`。
   - 审计：`security_check_fixed`（一次请求一次；detail 见 §3.4）；错误：SEC_001/002/003/004/035/AUTH_001/002/003/008/RATE_LIMITED。
   - JSON 示例：
     ```json
     // request
     { "items": ["root_ssh_login", "permit_empty_passwords"], "confirmDanger": true }
     // response
     { "code": 0, "message": "ok", "data": { "results": [ { "id": "root_ssh_login", "result": "succeeded", "message": "已将 PermitRootLogin 设置为 prohibit-password", "rolledBack": false }, { "id": "permit_empty_passwords", "result": "skipped", "message": "该项已通过，无需修复", "rolledBack": false } ], "scan": { "items": [], "summary": { "risk": 0, "info": 0, "pass": 12, "unknown": 0 }, "scannedAt": "2026-12-26T08:01:00Z" } } }
     ```

---

### 4.6 系统安全更新（投影实体：security_update_item）

#### 4.6.1 领域模型

**表结构组合**：无表（系统包管理器本机索引/通道实况只读投影；零台账、不缓存；安装结果落 `security_task.result.packages[]`）。

**安全更新包条目（security_update_item）字段**：

| 字段 | 类型 | 可空 | 说明 |
|------|------|------|------|
| name | string | 否 | 包名（标识；匹配 `^[a-z0-9][a-z0-9+.-]{0,127}$`） |
| currentVersion | string | 否 | 已装版本 |
| candidateVersion | string | 否 | 候选版本 |
| source | string | 否 | 来源仓库/套件（apt 为来源套件/Origin 组合文本或源套件；dnf 为 repo id） |
| summary | string | 是 | 包摘要（可空） |

- **安全更新口径（D-15）**：通道 `ListUpgradable` 返回升级候选（`UpgradablePackage{Name, CurrentVersion, CandidateVersion, Source, Origin, IsSecurity, Summary}`，B.5）。本域判定规则（以通道返回字段为准）：`IsSecurity==true` 或 apt 候选来源套件名以 `-security` 结尾或 `Origin` 为 `Debian-Security` / `Ubuntu` 安全源 → 计入 `securityUpdates`；其余计入 `otherUpgradableCount`（仅计数不列明细）。dnf 走 `check-update --security` 结果（通道标记 `IsSecurity`）。`manager` 为 `package_manager_family`（`apt` / `dnf`；`yum` 回退按通道探测结论，不直接支持）。接口仅返回安全更新条目（不含普通更新明细）。
- **安装基准（I-27）**：`update/install` 服务端重新调用 `ListUpgradable` 并按同一口径计算当前 `securityUpdates` 清单；请求 `packageNames` 必须全部属于该清单（SEC_040 `data.invalid` 列出不在清单/非法包名项；请求整体拒绝不建任务）；`all=true` 取当前全部安全更新包名；清单为空 → SEC_039。包数上限 `SECURITY_MAX_UPDATE_PACKAGES=200`（超限 SEC_001/SEC_040）。
- **任务结果**：worker 经 `SystemPackageGateway.InstallSystemPackages(ctx, names, onOutput)` 执行；逐包结果映射为 `SecurityTaskPackageResult`（`result` ∈ `security_task_package_result`；`currentVersion`/`targetVersion` 由通道结果提供，可为 null）；`rebootRequired` 判定：Debian/Ubuntu 检查 `/var/run/reboot-required` 存在；RHEL 尽力执行 `dnf needs-restarting -r`（退出码 1 表示需要重启；工具缺失/命令失败忽略并 `rebootNote` 说明）；**绝不自动重启**。
- **刷新索引**：`update/refresh` 仅管理员显式调用 → `RefreshIndex`（apt-get update / dnf makecache；用户主动联网 R-09 例外）→ 成功后重新 `ListUpgradable` 返回与 `update/list` 相同数据结构；失败 SEC_038（原列表接口仍可单独调用）。

**不变量**：

| 编号 | 不变量 | 违反处理 |
|------|--------|---------|
| I-26 | **默认只读本机索引**：`update/list` 不联网、不刷新索引、不缓存、不写审计；仅 `update/refresh` 显式联网（管理员 + 确认 + 审计 `security_update_index_refreshed`） | 服务层 list 调 `ListUpgradable`（通道只读本机索引）；refresh 独立接口 |
| I-27 | **安装基准与包名校验**：`update/install` 服务端重新查询当前安全更新清单为唯一基准；请求包名须合法且全部属于该清单；`all=true` 取全部；空清单 SEC_039；不信任前端 | 受理前校验（SEC_039/040/SEC_001）；任务创建同事务 |
| I-28 | **不自动重启与不可回滚风险提示**：任务执行不触发系统/服务重启；强确认 risks 必含不可自动回滚/可能影响运行中服务/不自动重启提示；重启需求仅结果提示（`rebootRequired`/`rebootNote`） | 确认风险项固定文案；worker 无重启调用 |

**领域服务**：SecurityUpdateService（通道探测 / `ListUpgradable` 安全更新拆分 / 索引刷新 / 安装基准校验与任务受理；FR-17/18）、SecurityTaskService（创建任务同事务与互斥；§4.1.1）；依赖 `SystemPackageGateway`（B.5）、`AuditService.Record`（B.1）；编译期常量见 §3.4（`SECURITY_MAX_UPDATE_PACKAGES` / `SECURITY_INSTALL_TIMEOUT`）。

#### 4.6.2 接口设计

**接口清单（3 个：读 1 + 写 2）**：

| 接口 | 方法 | 权限键 | 对应 FR |
|------|------|--------|---------|
| /security/update/list | GET | security.view | FR-17 |
| /security/update/refresh | POST | security.manage | FR-17 |
| /security/update/install | POST | security.manage | FR-18 / FR-01 |

1. **GET /security/update/list**
   - query：无。
   - 处理：平台 SEC_002；调 `SystemPackageGateway.DetectSystemChannel`（不可用/不支持 → SEC_036 data.reason）→ `ListUpgradable`（失败 → SEC_037 data.reason）→ 按 §4.6.1 口径拆分为 `securityUpdates` 与 `otherUpgradableCount` → 返回 `checkedAt`（本次查询时间）。
   - 响应 data：`SecurityUpdateListData { manager: package_manager_family, securityUpdates: SecurityUpdatePackage[], otherUpgradableCount: number, checkedAt: string }`。
   - 审计：—；错误：SEC_002/036/037/AUTH_001/002/008/RATE_LIMITED。
   - JSON 示例：
     ```json
     { "code": 0, "message": "ok", "data": { "manager": "apt", "securityUpdates": [ { "name": "openssl", "currentVersion": "3.0.2-0ubuntu1.10", "candidateVersion": "3.0.2-0ubuntu1.15", "source": "noble-security", "summary": "Secure Sockets Layer toolkit" } ], "otherUpgradableCount": 3, "checkedAt": "2026-12-26T08:00:00Z" } }
     ```

2. **POST /security/update/refresh**
   - 请求体：`{confirmDanger?: boolean}`。
   - 校验顺序：平台 SEC_002；通道探测 SEC_036；确认 SEC_004（risks=[{code:"refresh_index", message:"将联网刷新本机软件源索引（需要网络连接）"}]）；`RefreshIndex`（失败 SEC_038 data.reason）；成功后 `ListUpgradable`（失败 SEC_037）→ 审计 `security_update_index_refreshed` → 返回列表数据。
   - 响应 data：`SecurityUpdateListData`（与 update/list 相同）。
   - 审计：`security_update_index_refreshed`；错误：SEC_002/004/036/037/038/AUTH_001/002/003/008/RATE_LIMITED。
   - JSON 示例：`// req { "confirmDanger": true }` → `{ "code": 0, "message": "ok", "data": { "manager": "dnf", "securityUpdates": [], "otherUpgradableCount": 0, "checkedAt": "2026-12-26T08:05:00Z" } }`。

3. **POST /security/update/install**
   - 请求体：`{packageNames?: string[], all?: boolean, confirmDanger?: boolean}`（`packageNames` 非空数组与 `all=true` 恰选其一；两者均无或同时提供 → SEC_001 fields）。
   - 校验顺序：字段（类型/互斥/去重/≤200）SEC_001 → 平台 SEC_002 → 通道探测 SEC_036 → 重新查询当前安全更新列表（失败 SEC_037）→ 计算目标包清单：`all=true` 取全部；为空 → SEC_039；`packageNames` 全部须合法且属于清单（否则 SEC_040 data.invalid=[...]；不建任务）→ 确认 SEC_004（risks=[{code:"security_update_install", message:"系统包更新不可自动回滚、可能影响运行中的服务，且安装后不会自动重启系统或服务", packageCount, packages:[...]（≤200）}]）；`confirmDanger!=true` 时返回；→ 在途任务互斥（`InFlight`；存在 → SEC_041 data.taskId）→ 创建 `security_update_install` 任务（同事务 INSERT pending + `security_task_created` 审计）→ 提交后启动 worker → 返回。
   - 响应 data：`UpdateInstallResult { taskId: number, action: "security_update_install", status: "pending", packageNames: string[] }`。
   - 审计：`security_task_created`（同事务，由任务服务写）；错误：SEC_001/002/004/036/037/039/040/041/AUTH_001/002/003/008/RATE_LIMITED。
   - JSON 示例：
     ```json
     // request（首次不带确认 → SEC_004；确认后重试）
     { "packageNames": ["openssl", "curl"], "confirmDanger": true }
     // response
     { "code": 0, "message": "ok", "data": { "taskId": 7, "action": "security_update_install", "status": "pending", "packageNames": ["openssl", "curl"] } }
     ```

---

## 5. 模块清单汇总

### 5.1 对外服务清单（HTTP 接口）

本模块无对外 OHS 服务契约（不向其他模块提供业务 OHS；被引用零项）；对外仅 **41 个 HTTP 接口**（读 15 + 写 26；消费方=前端 `/security` 页 admin/readonly）：

| # | 接口 | 方法 | 权限键 | 消费方 | 契约要点 |
|---|------|------|--------|--------|---------|
| 1 | /security/task/list | GET | security.view | 前端任务记录（两角色） | 安全任务列表（action/status 筛选 + 分页 + inFlightTaskId） |
| 2 | /security/task/detail | GET | security.view | 前端任务记录（两角色） | 任务详情（逐包结果/输出尾部/失败原因/重启提示） |
| 3 | /security/ssh/status | GET | security.view | 前端 SSH 页签（两角色） | sshd 安装/运行态 + Include + 12 受管项生效值/来源 |
| 4 | /security/ssh/config | GET | security.view | 前端 SSH 页签（两角色） | 主配置与已包含 drop-in 只读原文（截断标注） |
| 5 | /security/ssh/update | POST | security.manage | 前端 SSH 页签（admin） | 12 受管项保存（防锁死硬拒绝/风险强确认/写回管线/幂等） |
| 6 | /security/ssh-key/list | GET | security.view | 前端 SSH 页签（两角色） | 可管理用户公钥类型/指纹/注释/权限状态（不返回原文） |
| 7 | /security/ssh-key/add | POST | security.manage | 前端 SSH 页签（admin） | 粘贴单行公钥添加（类型白名单/查重/备份） |
| 8 | /security/ssh-key/delete | POST | security.manage | 前端 SSH 页签（admin） | 按指纹删除（备份） |
| 9 | /security/ssh-key/fix-permissions | POST | security.manage | 前端 SSH 页签（admin） | 修正 `.ssh` 700 / `authorized_keys` 600 / 属主 |
| 10 | /security/fail2ban/status | GET | security.view | 前端登录防护页签（两角色） | fail2ban 安装态/版本/服务态/全部 jail 计数 |
| 11 | /security/fail2ban/logs | GET | security.view | 前端登录防护页签（两角色） | 日志尾部（file 优先/journal 回退/不可用标注） |
| 12 | /security/fail2ban/install | POST | security.manage | 前端登录防护页签（admin） | 安装 fail2ban（异步任务 fail2ban_install；已装幂等提示） |
| 13 | /security/fail2ban/start | POST | security.manage | 前端登录防护页签（admin） | 启动 fail2ban.service |
| 14 | /security/fail2ban/stop | POST | security.manage | 前端登录防护页签（admin） | 停止 fail2ban.service |
| 15 | /security/fail2ban/restart | POST | security.manage | 前端登录防护页签（admin） | 重启 fail2ban.service |
| 16 | /security/fail2ban/enable | POST | security.manage | 前端登录防护页签（admin） | 开启开机自启 |
| 17 | /security/fail2ban/disable | POST | security.manage | 前端登录防护页签（admin） | 关闭开机自启 |
| 18 | /security/jail/get | GET | security.view | 前端登录防护页签（两角色） | sshd jail 5 参数当前值（未装 installed=false） |
| 19 | /security/jail/update | POST | security.manage | 前端登录防护页签（admin） | sshd jail 参数保存（受管文件/校验回滚/重启） |
| 20 | /security/ban/list | GET | security.view | 前端登录防护页签（两角色） | sshd 封禁 IP 列表 + 全部 jail 概览 |
| 21 | /security/ban/unban | POST | security.manage | 前端登录防护页签（admin） | 解封 sshd jail 指定 IP（格式/在列校验 + 确认） |
| 22 | /security/user/list | GET | security.view | 前端系统用户页签（两角色） | 系统用户列表（搜索/筛选/分页；口令派生布尔脱敏） |
| 23 | /security/user/detail | GET | security.view | 前端系统用户页签（两角色） | 用户详情（组/sudo 来源/SSH 公钥摘要/登录信息） |
| 24 | /security/user/create | POST | security.manage | 前端系统用户页签（admin） | 创建普通登录用户（家目录/shell/主组/附加组） |
| 25 | /security/user/delete | POST | security.manage | 前端系统用户页签（admin） | 删除普通登录用户（默认保留家目录；删家目录额外确认） |
| 26 | /security/user/lock | POST | security.manage | 前端系统用户页签（admin） | 锁定普通用户（幂等） |
| 27 | /security/user/unlock | POST | security.manage | 前端系统用户页签（admin） | 解锁普通用户（幂等） |
| 28 | /security/user/reset-password | POST | security.manage | 前端系统用户页签（admin） | 重置普通用户密码（stdin 不回显不落库） |
| 29 | /security/group/list | GET | security.view | 前端用户组与 sudo 页签（两角色） | 用户组列表（成员/主组归属/是否系统组） |
| 30 | /security/group/create | POST | security.manage | 前端用户组与 sudo 页签（admin） | 创建非系统组 |
| 31 | /security/group/delete | POST | security.manage | 前端用户组与 sudo 页签（admin） | 删除非系统组（无成员且非主组） |
| 32 | /security/group/add-member | POST | security.manage | 前端用户组与 sudo 页签（admin） | 添加组成员（普通用户 + 非系统组；幂等） |
| 33 | /security/group/remove-member | POST | security.manage | 前端用户组与 sudo 页签（admin） | 移除组成员（主组拒绝；幂等） |
| 34 | /security/sudo/list | GET | security.view | 前端用户组与 sudo 页签（两角色） | sudoers.d 文件清单与授权摘要（外部只读） |
| 35 | /security/sudo/save | POST | security.manage | 前端用户组与 sudo 页签（admin） | 新建/更新面板管理授权项（visudo 双校验） |
| 36 | /security/sudo/delete | POST | security.manage | 前端用户组与 sudo 页签（admin） | 删除面板管理授权项（备份 + 全量校验） |
| 37 | /security/check/scan | GET | security.view | 前端安全巡检页签（两角色） | 12 项基线实时只读扫描（状态/证据/建议/可修复） |
| 38 | /security/check/fix | POST | security.manage | 前端安全巡检页签（admin） | 可修复项一键修复（逐项复用管线 + 自动复扫） |
| 39 | /security/update/list | GET | security.view | 前端安全更新页签（两角色） | 待更新安全包列表（本机索引只读，不联网） |
| 40 | /security/update/refresh | POST | security.manage | 前端安全更新页签（admin） | 显式刷新软件源索引并重新检查（联网，R-09 例外） |
| 41 | /security/update/install | POST | security.manage | 前端安全更新页签（admin） | 提交安全更新安装任务（强确认/包名校验/互斥） |

**跨模块消费（出站 OHS）**：见 §3.6（B.1~B.5 已同步 + 既有复用）；无 CLI 通道；无对外 OHS 提供。

### 5.2 SQL 清单（SQLite 侧，全部参数绑定）

| # | SQL | 场景 |
|---|-----|------|
| 1 | INSERT INTO security_task (action,status,package_names,requested_by,created_at,updated_at) VALUES (?, 'pending', ?, ?, ?, ?) | 创建任务（fail2ban_install / security_update_install；与互斥判定同事务，I-01/I-02） |
| 2 | SELECT id, action, status, package_names, output_tail, error, result, requested_by, created_at, updated_at, started_at, finished_at FROM security_task WHERE id = ? | 任务详情（不存在 → SEC_042） |
| 3 | SELECT ... FROM security_task WHERE (? = '' OR action = ?) AND (? = '' OR status = ?) ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ? | 任务列表（action/status 可选筛选 + 分页） |
| 4 | SELECT COUNT(*) FROM security_task WHERE (? = '' OR action = ?) AND (? = '' OR status = ?) | 任务列表 total |
| 5 | SELECT ... FROM security_task WHERE status IN ('pending','running') ORDER BY id DESC LIMIT 1 | 在途任务（互斥校验 / inFlightTaskId；I-01） |
| 6 | UPDATE security_task SET status = 'running', started_at = ?, updated_at = ? WHERE id = ? AND status = 'pending' | worker 取出任务置 running（条件更新防重复执行） |
| 7 | UPDATE security_task SET status = ?, result = ?, error = ?, output_tail = ?, finished_at = ?, updated_at = ? WHERE id = ? AND status = 'running' | 终态定格（succeeded/failed；与 finished 审计同事务，I-03） |
| 8 | UPDATE security_task SET status = 'failed', error = '面板重启中断', finished_at = ?, updated_at = ? WHERE status IN ('running','pending') | 启动恢复孤儿 running 与遗留 pending 任务（一并终态化防互斥死锁，I-04） |

> 事务边界：SQL#1 与 `security_task_created` 审计同事务；SQL#7 与 `security_task_finished` 审计同事务；SQL#8 与 `security_task_finished` 审计（failure，error=「面板重启中断」）同事务；SQL#6 为单语句条件更新；列表/详情为只读查询。SQL#3/#4 的 `...` 即 §4.1.1 字段表全列。

### 5.3 DDL

```sql
-- 050_security_task.sql（迁移 050，server-security D3 定稿）——安全变更任务台账（security_task 聚合根，单表）。
-- 纯建表，无外键；package_names / result 为 JSON 文本列（空数组 '[]' / 空串 ''）；不含敏感信息。
-- 全机单在途安全任务互斥由部分唯一表达式索引承载（D-03 / I-01）：status IN ('pending','running') 的行至多一条。
CREATE TABLE security_task (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  action        TEXT    NOT NULL CHECK (action IN ('fail2ban_install','security_update_install')),
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  package_names TEXT    NOT NULL DEFAULT '[]',
  output_tail   TEXT    NOT NULL DEFAULT '',
  error         TEXT    NOT NULL DEFAULT '',
  result        TEXT    NOT NULL DEFAULT '',
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
);
CREATE INDEX idx_security_task_status ON security_task(status);
CREATE INDEX idx_security_task_created ON security_task(created_at);
CREATE UNIQUE INDEX idx_security_task_inflight ON security_task(status IN ('pending','running')) WHERE status IN ('pending','running');
```

**升级测试要求**：全新安装后表存在且为空；首次创建 pending 任务成功、第二条 pending/running 插入被 `idx_security_task_inflight` 拒绝（互斥）；任务终态后新任务可创建；`action`/`status` CHECK 越界被拒；`package_names` / `result` JSON 编解码往返一致；既有库升级（049→050）不破坏其他表（纯建表）；重启恢复（pending/running→failed）测试可执行；迁移重放幂等。**迁移号占用**：050 由 server-security 占用（迁移 050）；后续批次自 051 起；本模块零其他 DDL/迁移。

## 6. 更新记录

### 6.1 变更记录

| 版本 | 日期 | 变更类型 | 变更摘要 | 目标节号 |
|------|------|---------|---------|---------|
| v1.0 | 2026-12-26 | `initial` + `table_added` + `interface_added` + `state_added` + `enum_added` + `rule_added` | 首次生成（基于 prd-server-security.md v1.0 / domain-model.md v1.40 / D1 三文档 v1.0；⚠️A1~A18 设计默认——2026-12-26 用户睡前授权自动确认（临时规则）：全部按默认口径确认）：**41 个 HTTP 接口**（读 15 GET：task/list·detail、ssh/status·config、ssh-key/list、fail2ban/status·logs、jail/get、ban/list、user/list·detail、group/list、sudo/list、check/scan、update/list；写 26 POST：ssh/update、ssh-key/add·delete·fix-permissions、fail2ban/install·start·stop·restart·enable·disable、jail/update、ban/unban、user/create·delete·lock·unlock·reset-password、group/create·delete·add-member·remove-member、sudo/save·delete、check/fix、update/refresh·install）；1 表 DDL `security_task`（迁移 050，纯建表 + 3 索引含全机单在途任务互斥部分唯一表达式索引）；44 错误码 SEC_001~044（全局唯一）；23 审计动作码；5 项 D2 定稿枚举引用（security_task_action / security_task_status / security_check_status / ssh_permit_root_login / ssh_key_type）+ **2 项 D3 新增枚举定稿**（security_check_fix_result / security_task_package_result）；1 个状态机 security_task_status 四态；27 项设计决策 D-01~D-27；前端调用契约 §3.5 与 `server-security-frontend-contract.md`；跨模块 B.1~B.5 已同步（2026-12-26 提供方 API 文档登记）；M1~M5 机械自检与 GL 逐条核查通过 | 1.3 / 3.1~3.6 / 4.1~4.6 / 5.1~5.3 / 6.4 / 6.5 |
| v1.0（Gate 1 WARN 自动修复轮，不升版本） | 2026-12-26 | `rule_changed`（文档同步 + 契约措辞订正） | Gate 1 第 1 轮 WARN 自动修复：①D-17/D-23/D-27、§1.5/§3.2/§3.3/§3.5/§3.6 回填已落定结果（图标 `shield`、B.1~B.5 已同步：api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）；②§4.2.2 复用规则校验顺序与 ssh/update 明细统一（写互斥 → 对象存在/范围 → 硬拒绝 → 幂等〔不要求 confirmDanger，直接 changed=false〕→ 风险计算 → 确认 SEC_004 → 备份/写入/校验回滚/审计）；③§3.4 业务常量表补 `SECURITY_SSH_DEFAULTS`，§4.2.1 默认值说明改为已定稿口径；④§4.4.2 不变量编号笔误订正为 `I-21`；⑤§4.1.1 补「本聚合根无标签池、无独立操作日志表（变更经 account-auth 审计追溯）」；⑥§3.5 页签/2s 轮询/图标/落点定稿；⑦⚠️A1~A18 按 2026-12-26 用户睡前授权临时规则自动确认 | 1.3 / 1.5 / 3.2 / 3.3 / 3.4 / 3.5 / 3.6 / 4.1.1 / 4.2.1 / 4.2.2 / 4.4.2 / 6.1 |

**本次变更影响范围（Step 7 首次成文，供 Gate 1 / 代码阶段）**：

| 影响面 | 结论 |
|--------|------|
| 领域模型 | 新增 server-security 业务域（支撑域，domain-model v1.40）：1 聚合根 `security_task`（迁移 050，四态状态机）+ 1 域内对象-实体 安全任务包结果（内嵌 result JSON）+ 9 投影实体（零台账）；无子流程；无关联领域对象 |
| 新增接口 | 41 个 HTTP 接口（15 GET 读 + 26 POST 写），路径全部 `/security/{resource}/{action}` 三段式；无对外 OHS 提供；无 CLI 接口 |
| 状态流转 | 新增 1 个状态机 `security_task_status`（pending → running → succeeded / failed；重启恢复 pending/running→failed；终态不可逆；无取消/无审批） |
| 枚举 | 5 项 D2 定稿引用（security_task_action / security_task_status / security_check_status / ssh_permit_root_login / ssh_key_type）+ 2 项 D3 新增定稿入池（security_check_fix_result / security_task_package_result）；复用 package_manager_family / panel_role / audit_action / audit_result / audit_source（不扩值） |
| 错误码 | 新增 44 个 `SEC_001~044`（全局唯一，已核对无占用）；复用 AUTH_001/002/003/008 与 RATE_LIMITED；执行期错误 SEC_043/044 写入 task.error 文本 |
| 存储/迁移 | 迁移 050 新增 `security_task` 表（纯建表、无种子行）；除该表外零持久化（系统实况/配置文件/包索引为事实源；备份 `{面板数据目录}/security-backup/` 文件事实源，保留 20 份）；巡检不落库 |
| 权限/菜单 | 权限键 `security.view` / `security.manage`（目录 40→42、readonly 16→17）；菜单 `security`（Permission `security.view` / Order 710 / Icon `shield` / Visibility [admin, readonly]）；**B.1/B.2 已同步**（api-account-auth v2.14 / api-panel-core v3.10，2026-12-26） |
| 审计 | 新增 23 个审计动作码（§3.4 表；已同步入 api-account-auth.md v2.14 §3.4 字典 B.1，259→282）；全部变更写审计、detail 脱敏；查看类/只读扫描/幂等无变更不写审计 |
| 跨模块 | B.1 account-auth（权限键 + 审计字典）、B.2 panel-core（菜单/路由）、B.3 firewall（只读放行查询 OHS）、B.4 service-mgmt（SysdGateway + `ReloadUnit` + JournalGateway）、B.5 env-mgmt（系统包通道 OHS `SystemPackageGateway`）——均已同步（2026-12-26 提供方 API 文档登记）；无外部业务系统 ACL（仅管理员显式刷新索引联网 R-09 例外） |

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

语义化版本：vMAJOR.MINOR——结构/接口增删改升 MAJOR；字段/枚举/规则微调升 MINOR；本文档随模块迭代在 6.1 追加行。

### 6.4 机械自检表（M1~M5，Step 6 全文档核对）

| # | 机械自检项 | 结果 | 说明 |
|---|-----------|------|------|
| M1 | 章节结构完整（🔒 1.x / 2.x / 3.x / 4.x / 5.x / 6.x 齐备） | ✅ | 1.1~1.5 / 2（单聚合说明）/ 3.1~3.6 / 4.1~4.6（含各对象领域模型与接口设计）/ 5.1~5.3 / 6.1~6.5 齐备；第 2 章为单聚合根说明（无跨聚合）；无子流程（4.1.3 注明） |
| M2 | 接口路径格式（`/domain/resource/action` 三段式） | ✅ 41/41 | 全部 `/security/{resource}/{action}`（resource ∈ task/ssh/ssh-key/fail2ban/jail/ban/user/group/sudo/check/update）；无四段路径、无动词混排 CRUD；示例 `GET /security/ssh/status`、`POST /security/ssh/update`、`POST /security/user/reset-password`、`POST /security/sudo/save` |
| M3 | 枚举引用有定义且无重复 | ✅ | 5 项 D2 定稿（security_task_action / security_task_status / security_check_status / ssh_permit_root_login / ssh_key_type）+ 2 项 D3 新增定稿（security_check_fix_result / security_task_package_result）均在 `04-business-enum.md`；package_manager_family / panel_role / audit_action / audit_result / audit_source 均引用既有定稿；其余字符串取值已标注编译期常量（非枚举池）；无内联重定义 |
| M4 | 未完成标记残留（🔒 章节无空模板待填项） | ✅ | 全文无 `{按需填写}`、TODO、占位待填标记；JSON 示例中 `"…"` 仅为省略示意（非契约字段），`"<8-128字符>"` 为密码占位示例（不构成字段缺失） |
| M5 | 变更记录（6.1 含本次更新行） | ✅ | 6.1 含 v1.0 行（initial + table_added + interface_added + state_added + enum_added + rule_added，含目标节号）+ 本次变更影响范围表；6.2/6.3 在位 |

### 6.5 逐条核查（Step 6 全局模板合规 GL 逐条；结合 validation API 完整性清单与项目级裁剪）

| 编号 | 核查项 | 结果 | 证据 |
|------|--------|------|------|
| GL-001a | 文档头日期 ≥ 更新记录最新条目日期 | ✅ | 头部最后更新 2026-12-26 = 6.1 最新条目（v1.0 + Gate 1 WARN 自动修复轮行）日期 2026-12-26 |
| GL-001b | 必填章节存在且内容非空 | ✅ | 1~6 章全部非空（M1） |
| GL-002 | 选填/不填章节已注明跳过原因 | ✅ | 第 2 章单聚合根说明；4.1.3 无子流程注明；4.1.5 无 MQ/领域事件注明；无标签池/无操作日志表在 §4.1.1 说明（台账+审计追溯） |
| GL-003 | 混合模式声明与确认结果一致 | ✅ | D-19 MIXED 全自管声明；§3.3 权限模型与 §1.4 对象总览一致；无 `manage_mode` 字段 |
| GL-004 | 领域对象总览与第 4 章一一对应 | ✅ | §1.4 聚合根 security_task + 包结果 + 9 投影实体 ↔ §4.1~§4.6（投影对象按组在 §4.2~§4.6 展开） |
| GL-005 | 子流程与第 4 章一一对应 | ✅ | 无子流程（domain-model v1.40 第四部分；§4.1.3 一致） |
| GL-006 | 关联领域对象与关联域调用一一对应 | ✅ | 无关联领域对象（domain-model v1.40 第五部分）；§4.1.5 关联域调用列明 OHS 消费（B.1/B.5）与 §3.6 一致 |
| GL-007 | 第 3 章角色与第 4 章状态流转允许角色一致 | ✅ | §3.3 写接口 admin、读 admin+readonly；§4.1.2 状态触发者 admin（经 FR-06/FR-18 写接口）+ 系统机制（worker/启动恢复）；readonly 无状态变更 |
| GL-008 | 第 3 章依赖方与第 4 章领域事件消费方一致 | ✅ | 无 MQ/领域事件；§3.2 依赖表与 §1.5 上下文映射、§3.6 跨模块契约一致（B.1~B.5 已同步） |
| GL-009 | 接口路径全部为三级路径格式 | ✅ | 41/41 三段式（M2；D-01） |
| GL-010 | HTTP 方法统一 POST（通用模板）/ 项目级裁剪 | ✅（项目裁剪） | 项目既有约定读=GET 写=POST（backend-02 §3；§3.1）；本模块读 15 GET + 写 26 POST；已在 §3.1 与 D-01 登记项目偏差 |
| GL-011 | 响应格式统一 Result<T>（通用模板）/ 项目包络 | ✅（项目裁剪） | 项目统一包络 `{code,message,data}`（§3.1/D-02；backend-02 §1 `msg` 偏差已在接口规约登记） |
| GL-012 | 写操作接口全部包含权限校验规则 | ✅ | 26 个 POST 均 `security.manage` + CSRF（§3.3 矩阵）；写接口均含 confirmDanger 等校验规则（§3.1/D-17/D-26） |
| GL-013 | 状态定义与流转表完整（含触发与终态） | ✅ | §4.1.2 四态流转表（pending→running→succeeded/failed；pending/running→failed 重启恢复；终态不可逆）；D-04 |
| GL-014 | 不变量与接口校验一致 | ✅ | I-01~I-07（§4.1.1）+ I-08~I-13（§4.2.1）+ I-14~I-17（§4.3.1）+ I-18~I-22（§4.4.1）+ I-23~I-25（§4.5.1）+ I-26~I-28（§4.6.1）与各接口前置校验/错误码对应（SEC_041/011/012/015/016/021/024/025/026/027/028/029/030/032/033/034/035/039/040/001 等） |
| GL-015 | 错误码全局唯一且与接口对应 | ✅ | SEC_001~044 全表 §3.4；已核对 `backend/internal/errcode`、既有 API 文档与工作区无 SEC_ 前缀占用；每接口错误列表指向 §3.4；复用 AUTH_*/RATE_LIMITED |
| GL-016 | 错误码含权限拒绝/鉴权复用 | ✅ | §3.4 表尾 AUTH_001/002/003/008 + RATE_LIMITED 复用说明；§3.3 矩阵每接口权限守卫 |
| GL-017 | DDL 与字段表/索引/约束一致 | ✅ | §5.3 DDL 与 §4.1.1 字段表逐列一致（12 列）；3 索引（status/created/inflight 部分唯一表达式索引）；CHECK（action 两值/status 四值）与枚举池一致 |
| GL-018 | 业务常量与接口/校验一致 | ✅ | §3.4 常量表（备份/SSH/fail2ban/sudoers/任务/巡检/更新/分页/保护范围）与 §4.1~§4.6 及 D-06~D-22 一致 |
| GL-019 | 审计动作码与接口/场景一致 | ✅ | §3.4 23 码表与各写接口及任务创建/终态/恢复一致；D-18；幂等/只读/失败不记审计口径一致 |
| GL-020 | 跨模块契约与同步登记 | ✅（已同步） | §3.6 B.1~B.5 表 + §1.5 上下文映射 + §3.2 依赖表三处一致；D-23；**B.1~B.5 已于 2026-12-26 在提供方 API 文档同步登记（api-account-auth v2.14 / api-panel-core v3.10 / api-firewall v1.4 / api-service-mgmt v1.3 / api-env-mgmt v1.15）并记入各文档更新记录** |
| GL-021 | API 文档引用的所有枚举在枚举池有定义 | ✅ | §3.4 枚举表 12 行（7 项本域 + 5 项既有）全部对应 `04-business-enum.md` 既有/定稿枚举；无未入池业务枚举（source/role/filter/principalType/id/fixAction/reason 等为编译期常量，已在 §3.4 表下说明非枚举池） |
| GL-022 | 枚举池无重复定义 | ✅ | 7 项 server-security 枚举在池中各一行；无重复标识；既有枚举仅引用不重定义 |
| GL-023 | 枚举字段取值与枚举池一致 | ✅ | §3.4 表列取值与池行逐值一致（security_task_action 2 值；security_task_status 4 值；security_task_package_result 3 值；security_check_status 4 值；security_check_fix_result 4 值；ssh_permit_root_login 4 值；ssh_key_type 7 值；package_manager_family 3 值；panel_role 2 值；audit_* 与池一致） |
| GL-024 | 枚举字段不内联定义新枚举 | ✅ | 所有枚举字段在 §4.1~§4.6 DTO/JSON 中仅引用 §3.4 已列枚举；编译期常量取值已明确标注为「非枚举池」 |
| GL-026 | 所有枚举字段均来源于枚举池 | ✅ | §4.1~§4.6 全部枚举字段（action/status/result/type/manager/role 等）均指向 §3.4 表列出的池枚举 |
| GL-027 | 每个枚举引用标注来源池文件名+章节号 | ✅ | §3.4 枚举表含「来源池」列（`04-business-enum.md`；5 项 D2 定稿 + 2 项 D3 新增定稿 + 既有定稿） |
| GL-028 | 系统/业务枚举引用指向正确池文件 | ✅ | 业务枚举均指 04-business-enum.md；公共枚举（HTTP/时间/分页约定）见 §3.1/D-02，未误并入业务枚举池 |
| GL-029 | detail 接口 AO 含 withXxx 布尔开关（通用模板）/ 项目级裁剪 | ✅（N/A 项目裁剪） | 项目既有模块 detail 返回完整聚合/详情 DTO（无 withXxx 开关约定，沿既有模块）；本模块 task/detail 返回完整 `SecurityTaskDetail`，user/detail 返回完整 `SecurityUserDetail` |
| GL-030 | 主表查询不受开关影响 / 子表查询包裹（通用模板） | ✅（N/A 项目裁剪） | 本模块唯一表无子表（JSON 列内嵌），无 withXxx 开关；DTO 一次返回 |
| GL-031 | 主数据类含 options 接口（通用模板） | ✅（N/A 项目裁剪） | 本模块非主数据类；候选数据经 ssh/status、jail/get、user/list、group/list、check/scan、update/list 等专用只读接口提供 |
| GL-032 | 枚举字典统一走 dict/batch（通用模板） | ✅（N/A 项目裁剪） | 项目枚举由编译期常量经前端 enums/类型共享与权限目录接口承载（无 dict/batch HTTP 端点约定，沿既有模块）；本模块 7 枚举写入 `04-business-enum.md` 与前端契约 |
| GL-CHK | 接口/字段/错误码/枚举/常量交叉引用无悬空 | ✅ | 41 接口 ↔ 18 FR ↔ 12 枚举（7 本域 + 5 既有）↔ 44 错误码 ↔ 23 审计码 ↔ 1 表/3 索引 ↔ 27 决策 ↔ 28 不变量 全部可互查；JSON 示例字段与 DTO 表一致；前端契约 41 函数与 §5.1 一一对应 |
| GL-CHK2 | 前端调用契约与后端接口一致 | ✅ | `server-security-frontend-contract.md` 41 函数与 §5.1/§4 接口逐一对应（路径/方法/请求/响应 data 形状）；TS 类型逐字段对齐 §4；只读=15 函数、admin=41 函数；确认两步（SEC_004）、任务轮询、错误处理表覆盖全部 SEC_ 码；只读负空间清单与 §3.3 一致 |
| GL-CHK3 | 跨文档口径一致 | ✅ | 与 prd-server-security.md v1.0（FR-01~18）、domain-model.md v1.40（security_task / 投影实体 / 状态机 / 迁移 050）、D1 三文档 v1.0（AA 附录B.2 B.1~B.5、附录D 清单）及枚举池 04-business-enum.md 逐项一致；B.1~B.5 已同步状态与 PRD 待对齐-3 一致（2026-12-26） |

## 待复核（无人值守默认项）

> 本节承接 D1 ⚠️A1~A18、D3 设计决策 D-01~D-27 与 D4 交互默认。**2026-12-26 用户睡前授权自动确认（临时规则）：⚠️A1~A18、7 项交互确认默认与 D4 自行裁定默认全部按默认口径确认（原默认文字保留）；B.1~B.5 跨模块已同步（2026-12-26 提供方 API 文档登记）**。
