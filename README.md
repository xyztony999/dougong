<p align="center">
  <img src="docs/assets/logo.svg" alt="斗拱 Dougong logo" width="120" />
</p>

<h1 align="center">斗拱 Dougong</h1>

<p align="center">
  <a href="https://github.com/xyztony999/dougong/releases/latest"><img src="https://img.shields.io/github/v/release/xyztony999/dougong?sort=semver&label=release" alt="Release" /></a>
  <a href="https://github.com/xyztony999/dougong/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/xyztony999/dougong/ci.yml?branch=main&label=CI" alt="CI" /></a>
  <a href="https://github.com/xyztony999/dougong/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-blue.svg" alt="License: GPL-3.0" /></a>
  <a href="https://github.com/xyztony999/dougong/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/xyztony999/dougong?filename=go.mod" alt="Go version" /></a>
  <a href="https://github.com/xyztony999/dougong/releases"><img src="https://img.shields.io/github/downloads/xyztony999/dougong/total?label=downloads" alt="Downloads" /></a>
  <a href="https://github.com/xyztony999/dougong/commits/main"><img src="https://img.shields.io/github/last-commit/xyztony999/dougong" alt="Last commit" /></a>
</p>

<p align="center"><b>嵌入你的服务器，而不是重装它。</b><br /><i>Embed into your server, not reinstall it.</i></p>

轻量级、开源、可接管存量环境的服务器运维面板——装上就能管理已有的 nginx、MySQL/MariaDB、Redis、systemd 服务与 Docker 容器，不需要重装任何东西。

A lightweight, open-source server panel built to **adopt your existing environment**: point it at the nginx, MySQL/MariaDB, Redis, systemd services and Docker daemon already running on your box — nothing gets reinstalled.

- 单二进制：Go 后端 + Vue 3 前端 go:embed 内嵌，SQLite 单文件存储，零运行时依赖 / Single static binary (Go + embedded Vue 3 SPA, SQLite, no runtime deps)
- 存量接管：nginx 配置扫描导入、round-trip 保真写回（raw 块保留）、已有实例自动发现 / Adopt-in-place: scan & import existing nginx configs with faithful round-trip writes, auto-discover running instances
- 可信：GPL-3.0、零遥测零回传、全变更审计、HttpOnly 会话 + CSRF + RBAC / Trustworthy: GPL-3.0, zero telemetry, full audit trail, HttpOnly sessions + CSRF + RBAC

## 功能 / Features

下表只列**已经发布**的功能，逐项与 [CHANGELOG](CHANGELOG.md) 的已发布版本对应。

| 模块 | 说明 |
|------|------|
| 账户与安全 / Auth | 初始化向导、密码 + TOTP 动态码、passkey（免密码登录与第二因素）、一次性恢复码、登录锁定、新设备识别、会话治理、审计日志、紧急救援 CLI、会话时长设置 |
| 面板基座 / Core | 面板配置、绑定域名、HTTPS（自签 / 上传 / Let's Encrypt；面板证书支持 DNS-01 与从网站证书安装/解除，换域名后可自救）、安全入口路径、菜单显示偏好、检查更新（默认关闭）、六套配色主题与明暗切换、界面语言（简体中文 / English）、访问频次管控、可信代理、管理 CLI 与交互式管理菜单 |
| 监控 / Monitoring | CPU·内存·磁盘·网络·负载实时与 24h 趋势（逐磁盘 / 逐网卡）、TOP 进程（条数可选 10/25/50，可结束或强制结束进程）、资源数量总览、自定义概览（卡片显隐排序、说明卡、快捷入口，按账号保存）、CPU/内存/磁盘/负载告警规则与面板内告警 |
| systemd 服务 / Services | 服务列表、启停重启、开机自启（dbus）、服务日志查看（尾部 200/500/1000 行与实时跟随） |
| 文件管理 / Files | 浏览、上传下载、大文件分块断点续传、Monaco 在线编辑、回收站（来源标记、按保留天数自动清理）、压缩解压、目录打包下载、权限属主（目录可选递归改权限） |
| 网站 / Sites | **存量 nginx 站点导入与可视化编辑**、配置编辑器、反向代理、安全响应头、多 server 块站点按块管理、nginx 配置加载目录检测、站点删除（可选网站根目录入回收站）与移出管理、ACME 证书（HTTP-01 / DNS-01，DNS 支持 Cloudflare / 阿里云 DNS / DNSPod）、手动导入与替换证书 |
| 项目托管 / Projects | Python 应用（venv + systemd）与 Node.js 项目（PM2）：创建、启停、开机自启、日志、.env 与启动参数、健康检查（只检查不重启）、一键建站 |
| 数据库 / Databases | MySQL/MariaDB 库·用户·授权·表级浏览与行编辑（可建表、插入行）·备份，Redis 状态·慢日志·key 浏览与编辑（写入 / 追加 / 删除 / 过期），MongoDB 用户与角色·集合与文档管理·Compass 连接指引，PostgreSQL 实例发现·库表浏览·备份，MySQL/MariaDB/PostgreSQL 单条 SQL 执行（最多返回 1000 行） |
| 数据库工具 / DB Tools | 一键部署 phpMyAdmin、mongo-express（安装 / 升级 / 卸载），经面板登录会话访问；IP 直连可用，面板启用 HTTPS 时自动提供 2087 端口；随面板入口路径、域名与数据库凭据变更自动跟随 |
| 环境管理 / Environments | nginx / Apache / Docker / MySQL / Redis / MongoDB / PHP-FPM / Node.js / Python / PostgreSQL 的安装·升级·卸载；每个环境有独立设置页（启停、常用配置、配置文件、版本切换、新版本提示、保存生效结果回报）；包与扩展管理（PHP 扩展 / pip / npm·bun·pnpm）；MySQL/MariaDB 跨大版本升级与卸载时可选删除数据；数据库装完自动创建管理账户 |
| 终端 / Terminal | 浏览器 xterm.js ↔ WebSocket ↔ PTY、空闲倒计时与继续使用、大文本粘贴确认与分片发送 |
| 防火墙 / Firewall | ufw / firewalld 自动识别、端口规则、监听对照；firewalld 服务规则、IP 黑白名单与区域管理，ufw IP 黑白名单；涉及面板端口的操作二次确认 |
| 容器 / Containers | 接管已有 Docker：容器·镜像·卷·网络·Compose 项目的查看与创建；镜像本机构建（目录 Dockerfile + 构建日志）；容器内终端；Compose 项目停止后仍可见、可删除 |
| 容器应用 / Container Apps | 按名称 / 镜像 / 端口创建并启动应用（可加环境变量、挂载、重启策略），启停、日志、一键建站 |
| 一键部署 / One-click Deploy | 内置 8 个应用 / 框架模板（WordPress、Cloudreve、Halo、Typecho、Alist、Gitea、Wiki.js、Nextcloud）随版本发布：填安装目录、端口、域名即可一键部署，自动建站反代与 HTTPS、复用已装 MySQL/MariaDB 建库建用户；已部署应用状态、启停、日志与移除 |
| Kubernetes 管理 / Kubernetes | 接管本机已有集群：查看命名空间、Deployment、Pod 与 Pod 日志；管理员可调整副本、滚动重启、删除 Pod |
| 计划任务与备份 / Cron & Backup | cron 管理（表达式释义与按时间选择）、站点 + MySQL/MariaDB/MongoDB/PostgreSQL 备份、本地 / rsync / S3 兼容目标（密钥加密）、目录增量上传、保留轮转、任务启停、备份产物下载 |

## 快速开始 / Quick Start

```bash
# 一键安装（systemd 发行版: Debian 11+ / Ubuntu 20.04+ / RHEL 9；从 GitHub Releases 下载并校验）
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash

# 升级 = 重复执行同一命令（二进制替换 + 重启；配置与数据不动）
```

### 国内服务器安装 / Installing from mainland China

国内直连 GitHub 常被 RST，脚本内置三条通道（安装时会自动提示）：

```bash
# ① 镜像前缀（对 github/raw/api 三源统一生效）
curl -fsSL https://ghproxy.com/https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
DOUGONG_MIRROR=https://ghproxy.com sudo -E bash install.sh

# ② 镜像不代理 api.github.com 时：指定版本跳过版本查询
DOUGONG_VERSION=v0.1.2 DOUGONG_MIRROR=https://ghproxy.com sudo -E bash install.sh

# ③ 本地模式（任意机器下载 Release 后上传，零外网依赖）
bash install.sh ./dougong-linux-amd64
```

镜像仅是传输通道——下载包仍强制 **sha256 校验**，完整性不受镜像方影响。

从源码构建（需要 Go 1.26+ 与 Node 20+，Go 版本以 [go.mod](go.mod) 为准）/ Build from source：

```bash
make build-linux          # 前端构建 + 内嵌 + linux/amd64 静态二进制 → release/dougong-linux-amd64
sudo bash install.sh release/dougong-linux-amd64   # 本地二进制安装
```

安装后查看监听端口（默认随机高位端口，防扫描）：`journalctl -u dougong -n 5 | grep listening`，浏览器访问完成初始化向导。CLI 初始化（无浏览器场景）：`dougong init -username admin`（密码经 `DOUGONG_INIT_PASSWORD` 注入）。

开发联调：后端 `cd backend && DOUGONG_ADDR=127.0.0.1:8080 go run ./cmd/dougong`，前端 `make dev`（Vite 把接口代理到 127.0.0.1:8080）。开发环境、测试与门控、提交规范见 [CONTRIBUTING.md](CONTRIBUTING.md)。

### 校验发布包 / Verify release artifacts

每个 Release 附带两个安装包、`sha256sums.txt`，以及它们各自的 Sigstore 签名包（`*.sigstore.json`）。签名由发布工作流用 GitHub 的 OIDC 身份完成（无密钥签名），仓库里不保存任何私钥。

安装脚本默认同时校验 sha256 与 Sigstore 签名；本机没有 `cosign` 时会自动检测架构并从 cosign 官方 Release 下载安装到 `/usr/local/bin/cosign`（自动安装失败时可显式设置 `DOUGONG_SKIP_SIGSTORE=1` 跳过签名校验，sha256 始终校验）。手工校验命令、签名身份与版本边界（v0.7.0 起提供签名包，v0.6.11 及更早没有）见 [SECURITY.md](SECURITY.md)「发布签名校验」。

## 安全设计 / Security

- 命令执行一律参数数组（`exec.CommandContext`），全仓禁 shell 拼接；CI 自动检查（`backend/cmd/noshellcheck`）/ arg-array command execution only, no shell concat, enforced in CI
- 配置写入固定流程：快照备份 → 修改 → `nginx -t` 校验 → 失败自动回滚 / backup → modify → `nginx -t` → auto-rollback
- 所有变更类操作写审计日志；零外部回传（除用户主动 ACME 证书申请）/ every mutation audited; zero phone-home
- 随机高位端口 + 可选随机安全入口路径 + 建议启用 HTTPS / random high port, optional secret entry path, HTTPS recommended
- 发布包经 Sigstore 无密钥签名，校验方法见 [SECURITY.md](SECURITY.md)「发布签名校验」/ release artifacts are signed with Sigstore keyless signing

## 文档 / Docs

- 官网文档站：[https://dougong.tonyxyz.com](https://dougong.tonyxyz.com)（默认域名 `https://dougong.pages.dev`）
- [SECURITY.md](SECURITY.md)：漏洞报告渠道、支持版本、发布签名校验
- [CONTRIBUTING.md](CONTRIBUTING.md)：开发环境、目录结构、分支与提交规范、测试与门控
- [CHANGELOG.md](CHANGELOG.md)：各版本变更（也是每个 GitHub Release 的正文）
- [docs/RELEASING.md](docs/RELEASING.md)：发版规定
- [e2e/README.md](e2e/README.md)：Playwright 冒烟的本地运行方式
- 设计全档案（业务架构、PRD、API 契约、交互规格、门控报告）见 [profiles/dougong-panel/workspace](profiles/dougong-panel/workspace/)，项目计划书见 [idea.md](profiles/dougong-panel/workspace/00-architecture/idea.md)

## 许可 / License

[GPL-3.0](LICENSE)
