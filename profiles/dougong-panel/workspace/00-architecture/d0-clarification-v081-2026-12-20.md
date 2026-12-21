# D0 需求澄清 — v0.8.1（跨模块大增量）

| 属性 | 值 |
|------|-----|
| 日期 | 2026-12-20 |
| 入口 | `/pipeline` 工作流模式；阶段计划按 6 批执行；Gate WARN 暂停等确认 |
| 版本 | **v0.8.1**（本轮只做到 Gate 2 与交付；是否发版另行确认） |
| 执行范围 | 注释未标注的功能项走完整流水线；`/design` 项只做设计；`/design /fix` 项做设计并修复 |

## 1. 需求原文（用户指定）

### 1.1 完整流水线项（纳入 v0.8.1）

1. **备份自动还原**（cron-backup）：现有备份产物（本机/S3 兼容目标）可一键还原；覆盖站点目录、MySQL/MariaDB、MongoDB、PostgreSQL。
2. **告警通知渠道**（monitoring）：邮件 SMTP、通用 Webhook，以及企微/钉钉/飞书等常用渠道预设；告警触发后发送通知并保留发送记录。
3. **一键部署增强**（app-mgmt）：
   - 本地自定义模板（用户自己的 compose 模板/配置）；
   - 已部署应用的配置修改、升级、备份；
   - 更多常用内置模板。
4. **PHP 多版本并存 + PHP-FPM pool 管理**（env-mgmt + site-mgmt）：可安装多个 PHP 版本并存；站点可选择 PHP 版本；可创建/管理 PHP-FPM pool。
5. **面板内在线更新**（panel-core）：面板检查版本后可下载、校验、原子替换并重启；失败可回滚；不做自动更新。
6. **监控增强**（monitoring）：
   - 历史指标落库，支持超过 24 小时的长期回看；
   - 多磁盘、多网卡的历史趋势；
   - 进程优先级调整（当前只能结束进程）。
7. **文件管理增强**（file-manager）：目录内文件搜索、路径输入跳转、文件版本历史、磁盘配额。
8. **网站管理增强**（site-mgmt）：
   - 证书导出；
   - 安全响应头逐项自定义、TLS 版本/加密套件、OCSP 装订；
   - Apache / Caddy 支持；
   - 未被 nginx 加载的配置块一键迁移到已加载目录。
9. **环境管理增强**（env-mgmt）：
   - 包清单「有新版本」检测；
   - 批量安装/升级；
   - pecl 安装 PHP 扩展；
   - 依赖树与包清单导出；
   - 配置文件历史版本回看。
10. **防火墙增强**（firewall）：
    - 按地区/国家封禁；
    - 端口转发、地址伪装、ICMP 阻断；
    - 出站方向规则；
    - ufw 应用配置规则。
11. **角色 CRUD**（account-auth）：从固定 admin/readonly 扩展为可创建、编辑、删除的角色与权限集合。

### 1.2 `/design` 项（只做设计）

- **文档同步欠账**：file-manager / monitoring / cron-backup / env-mgmt / docker-mgmt / app-mgmt / k8s-mgmt 的 PRD/API/PageSpec 与代码对齐；README 功能表补 v0.7/v0.8 已发布能力。

### 1.3 `/design /fix` 项（设计 + 修复）

- `install.sh` 增加 Sigstore 签名校验（当前只校验 sha256）。
- 新建 `SECURITY.md`。
- 清理两处 3 位 hex fallback（`#666`）。

## 2. 批次划分（入口已确认：按 6 批执行）

| 批次 | 模块 | 范围 | 设计 | 代码 |
|------|------|------|------|------|
| B1 运维闭环 | cron-backup、monitoring、panel-core | 备份还原、告警通知、监控历史/多磁盘多网卡/进程优先级、面板在线更新 | 完整 D1-D4 | 后端 + 前端 |
| B2 应用与站点 | app-mgmt、env-mgmt、site-mgmt | 自定义模板/已部署应用管理/更多模板、PHP 多版本 + pool | 完整 D1-D4 | 后端 + 前端 |
| B3 文件与网站 | file-manager、site-mgmt | 文件搜索/路径跳转/版本历史/磁盘配额、证书导出/安全头/TLS/OCSP/Apache-Caddy/配置迁移 | 完整 D1-D4 | 后端 + 前端 |
| B4 环境与安全 | env-mgmt、firewall、account-auth | 包管理增强、防火墙增强、角色 CRUD | 完整 D1-D4 | 后端 + 前端 |
| B5 文档同步 | 7 个模块 + README | `/design` 文档对齐 | 只做设计，不写代码 | 无 |
| B6 安装与安全收尾 | 仓库根、install.sh、SECURITY.md、前端两处 `#666` | Sigstore 验签、SECURITY.md、fallback 清理 | 设计 + 修复 | 仅修复 |

## 3. 设计默认口径（设计阶段可复核；Gate WARN 暂停时由用户确认）

- **备份还原**：仅管理员；恢复前强确认并自动创建恢复前快照；站点目录、MySQL/MariaDB、MongoDB、PostgreSQL 分别用原生工具还原；不做跨服务器恢复，不做定时自动还原。
- **告警通知**：SMTP 与通用 Webhook 为基础；企微/钉钉/飞书/Telegram 以预设模板实现；密钥加密保存、不回显；发送失败进入通知记录，不影响告警本身。
- **面板在线更新**：只检查 GitHub Releases（可配置 base URL）；下载后校验 sha256 与 Sigstore 签名；暂存 → 原子替换 → 重启；保留上一版二进制用于回滚；默认关闭，管理员手动触发。
- **监控历史**：SQLite 落库；默认保留 30 天，可配置 7–365 天；重启不丢历史；多磁盘/多网卡按设备分别存储；进程优先级只允许调整 nice 值，不允许实时优先级。
- **文件版本历史**：编辑保存时保留最近 N 版（默认 20，受总容量上限约束）；磁盘配额先做面板级目录配额统计与告警，是否启用文件系统配额由设计阶段按发行版能力决定。
- **PHP 多版本**：首批支持 Debian/Ubuntu 的 coinstallable PHP-FPM（sury/ondrej PPA）；RHEL 系是否同批支持由设计阶段按工作量与风险决定；站点选择版本与 pool，pool 可创建/编辑/删除。
- **Apache/Caddy**：抽象 web server adapter；存量 nginx 行为不变；Apache/Caddy 首批至少支持站点创建、启停、反代、证书部署；不迁移现有 nginx 站点。
- **角色 CRUD**：内置 admin / readonly 两个不可删除角色；自定义角色拥有细粒度权限集合；admin 始终全权；权限变更写审计；现有 readonly 用户行为保持不变。
- **防火墙**：按后端能力实现；ufw 与 firewalld 分别设计；高风险动作（端口转发、地址伪装、地区封禁）一律二次确认并写审计。
- **更多一键部署模板**：内置随版本发布，不做远端商店；新增模板数量与名单由设计阶段给出并经 Gate 1 复核。
- **文档同步**：只改文档，不改代码；README 功能表必须覆盖 v0.7/v0.8 已发布能力。
- **install.sh 验签**：默认校验 Sigstore；缺少 cosign 时明确提示并允许显式跳过（`DOUGONG_SKIP_SIGSTORE=1`），sha256 校验始终执行。

## 4. 约束

- 服务器配置信息、真实域名、IP、凭据不得进入仓库、设计文档或工作流产物。
- 不改变单机面板定位；多服务器/agent 不在本轮。
- 所有新增迁移号从 036 起预分配；新增错误码按模块前缀接力。
- 每个阶段产物归档后更新 `profiles/dougong-panel/workspace/INDEX.md`。
- Gate 1 / Gate 2 为 WARN 时暂停，等用户确认后继续；FAIL 阻断修复。
