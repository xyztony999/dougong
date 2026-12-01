<p align="center">
  <img src="docs/assets/logo.svg" alt="斗拱 Dougong logo" width="120" />
</p>

<h1 align="center">斗拱 Dougong</h1>

<p align="center">
  <a href="https://github.com/xyztony999/dougong/releases/latest"><img src="https://img.shields.io/github/v/release/xyztony999/dougong?sort=semver&label=release" alt="Release" /></a>
  <a href="https://github.com/xyztony999/dougong/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/xyztony999/dougong/ci.yml?branch=main&label=CI" alt="CI" /></a>
  <a href="https://github.com/xyztony999/dougong/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-blue.svg" alt="License: GPL-3.0" /></a>
  <a href="https://github.com/xyztony999/dougong/blob/main/backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/xyztony999/dougong?filename=backend%2Fgo.mod" alt="Go version" /></a>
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
| 账户与安全 / Auth | 初始化向导、密码 + TOTP 动态码、passkey（免密码登录与第二因素）、一次性恢复码、登录锁定、新设备识别、会话治理、审计日志、紧急救援 CLI |
| 面板基座 / Core | 面板配置、绑定域名、HTTPS（自签 / 上传 / Let's Encrypt）、安全入口路径、菜单、检查更新（默认关闭）、管理 CLI 与交互式管理菜单 |
| 监控 / Monitoring | CPU·内存·磁盘·网络·负载实时与 24h 趋势、TOP 进程、资源数量总览 |
| systemd 服务 / Services | 服务列表、启停重启、开机自启（dbus） |
| 文件管理 / Files | 浏览、上传下载、Monaco 在线编辑、回收站、压缩解压、权限属主 |
| 网站 / Sites | **存量 nginx 站点导入与可视化编辑**、配置编辑器、反向代理、ACME 证书（HTTP-01 / DNS-01，DNS 支持 Cloudflare / 阿里云 DNS / DNSPod）、手动导入与替换证书 |
| 项目托管 / Projects | Python 应用（venv + systemd）与 Node.js 项目（PM2）：创建、启停、开机自启、日志、.env 与启动参数、一键建站 |
| 数据库 / Databases | MySQL/MariaDB 库·用户·授权·表级浏览与行编辑·备份，Redis 状态·慢日志·key 浏览，MongoDB 用户与角色·集合与文档管理 |
| 数据库工具 / DB Tools | 一键部署 phpMyAdmin、mongo-express（安装 / 升级 / 卸载），经面板登录会话访问；IP 直连可用，面板启用 HTTPS 时自动提供 2087 端口 |
| 环境管理 / Environments | nginx / Apache / Docker / MySQL / Redis / MongoDB / PHP-FPM / Node.js / Python 的安装·升级·卸载；每个环境有独立设置页（启停、常用配置、配置文件、版本切换）；数据库装完自动创建管理账户 |
| 终端 / Terminal | 浏览器 xterm.js ↔ WebSocket ↔ PTY |
| 防火墙 / Firewall | ufw / firewalld 自动识别、端口规则、监听对照 |
| 容器 / Containers | 接管已有 Docker：容器·镜像·卷·网络·Compose 项目的查看与创建；Compose 项目停止后仍可见、可删除 |
| 容器应用 / Container Apps | 按名称 / 镜像 / 端口创建并启动应用（可加环境变量、挂载、重启策略），启停、日志、一键建站 |
| 计划任务与备份 / Cron & Backup | cron 管理、站点+数据库备份、保留轮转 |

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

从源码构建（需要 Go 1.26+ 与 Node 20+，Go 版本以 [backend/go.mod](backend/go.mod) 为准）/ Build from source：

```bash
make build-linux          # 前端构建 + 内嵌 + linux/amd64 静态二进制 → release/dougong-linux-amd64
sudo bash install.sh release/dougong-linux-amd64   # 本地二进制安装
```

安装后查看监听端口（默认随机高位端口，防扫描）：`journalctl -u dougong -n 5 | grep listening`，浏览器访问完成初始化向导。CLI 初始化（无浏览器场景）：`dougong init -username admin`（密码经 `DOUGONG_INIT_PASSWORD` 注入）。

开发联调：后端 `cd backend && DOUGONG_ADDR=127.0.0.1:8080 go run ./cmd/dougong`，前端 `make dev`（Vite 把接口代理到 127.0.0.1:8080）。开发环境、测试与门控、提交规范见 [CONTRIBUTING.md](CONTRIBUTING.md)。

### 校验发布包 / Verify release artifacts

每个 Release 附带两个安装包、`sha256sums.txt`，以及它们各自的 Sigstore 签名包（`*.sigstore.json`）。签名由发布工作流用 GitHub 的 OIDC 身份完成（无密钥签名），仓库里不保存任何私钥。安装脚本只做 sha256 校验，**签名需要手动校验**：

```bash
# 1) 先校验 sha256sums.txt 的签名（版本号换成你下载的那个）
cosign verify-blob sha256sums.txt --bundle sha256sums.txt.sigstore.json \
  --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/vX.Y.Z" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com"

# 2) 再用校验过的 sha256sums.txt 核对安装包
sha256sum -c sha256sums.txt --ignore-missing
```

也可以直接校验某个安装包自己的签名：

```bash
cosign verify-blob dougong-linux-amd64.tar.gz --bundle dougong-linux-amd64.tar.gz.sigstore.json \
  --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/vX.Y.Z" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
```

- `certificate-identity` 是「仓库 + 工作流文件 + 触发它的 ref」；发版由 tag 触发，所以 ref 就是 `refs/tags/<版本号>`。
- `certificate-oidc-issuer` 是 GitHub 的 OIDC 颁发方。这两个取值定义在 [.github/workflows/release.yml](.github/workflows/release.yml) 顶部，两条都要写全，不要用通配匹配。
- 首次校验需要联网获取 Sigstore 的信任根；cosign 的安装见 [sigstore/cosign](https://github.com/sigstore/cosign)。
- 签名从引入这套流程的那个版本开始提供；此前的 Release（v0.6.10 及更早）没有签名包，只能做 sha256 校验。

## 安全设计 / Security

- 命令执行一律参数数组（`exec.CommandContext`），全仓禁 shell 拼接；CI 自动检查（`backend/cmd/noshellcheck`）/ arg-array command execution only, no shell concat, enforced in CI
- 配置写入固定流程：快照备份 → 修改 → `nginx -t` 校验 → 失败自动回滚 / backup → modify → `nginx -t` → auto-rollback
- 所有变更类操作写审计日志；零外部回传（除用户主动 ACME 证书申请）/ every mutation audited; zero phone-home
- 随机高位端口 + 可选随机安全入口路径 + 建议启用 HTTPS / random high port, optional secret entry path, HTTPS recommended
- 发布包经 Sigstore 无密钥签名，校验方法见上文「校验发布包」/ release artifacts are signed with Sigstore keyless signing

## 文档 / Docs

- [CONTRIBUTING.md](CONTRIBUTING.md)：开发环境、目录结构、分支与提交规范、测试与门控
- [CHANGELOG.md](CHANGELOG.md)：各版本变更（也是每个 GitHub Release 的正文）
- [docs/RELEASING.md](docs/RELEASING.md)：发版规定
- [e2e/README.md](e2e/README.md)：Playwright 冒烟的本地运行方式
- 设计全档案（业务架构、PRD、API 契约、交互规格、门控报告）见 [profiles/dougong-panel/workspace](profiles/dougong-panel/workspace/)，项目计划书见 [idea.md](profiles/dougong-panel/workspace/00-architecture/idea.md)

## 许可 / License

[GPL-3.0](LICENSE)
