---
slug: quick-start/install
title: 安装与首次登录
summary: 在 systemd 发行版上安装斗拱面板，完成初始化向导并用管理员账号登录。
category: quick_start
order: 10
updated: 2026-12-26
modules: [panel-core, account-auth]
relatedErrorCodes: [AUTH_001, AUTH_002]
---

## 安装前准备

- 一台 Linux 服务器，使用 systemd 管理服务（Debian、Ubuntu、CentOS、Rocky 等常见发行版均可）。
- 架构为 amd64 或 arm64。
- 一个可用的域名或 IP 地址，例如 example.com 或 203.0.113.10。

## 一键安装

在服务器上以 root 执行安装脚本：

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
```

安装脚本会先校验 sha256，再用 Sigstore 校验发布签名；本机缺少 cosign 时会尝试自动安装。安装完成后会打印面板访问地址。

## 首次登录

1. 在浏览器打开安装脚本输出的地址。
2. 首次访问会进入初始化向导，按提示设置管理员账号与密码。
3. 完成后使用管理员账号登录，即可看到监控、站点、数据库、文件等菜单。

> 忘记管理员密码时可在服务器上使用 `dougong reset-password` 重置，具体子命令见 [CLI 与配置参考](../reference/cli)。

## 下一步

- 想快速了解界面结构，继续阅读 [面板导览](first-panel-tour)。
- 需要分配只读账号或自定义角色，请查看 [安全与权限](../security/permissions)。
- 遇到错误码时，在 [错误码大全说明](../error-codes/overview) 中查找处理建议。
