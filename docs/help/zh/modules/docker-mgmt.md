---
slug: modules/docker-mgmt
title: 容器管理
summary: 接管 Docker 容器、镜像、卷、网络、Compose 项目与一键部署应用。
category: module_manual
order: 100
updated: 2026-12-26
modules: [docker-mgmt]
relatedErrorCodes: [DK_]
---

## 模块定位

容器管理接管本机已有 Docker 资源，支持容器、镜像、卷、网络、Compose 项目与容器日志、终端，并提供镜像构建与镜像拉取。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `containers` | 容器 |
| `images` | 镜像 |
| `volumes` | 卷 |
| `networks` | 网络 |
| `compose` | Compose 项目 |
| `apps` | 应用 |
| `build` | 镜像构建 |

## 常用操作

1. 删除卷或网络前确认没有容器仍在使用。
2. Compose 项目停止后仍会保留在列表中，可按需删除。
3. 容器内终端与部分写操作受权限键控制。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`DK_`。遇到问题时先在错误码页面按码查询处理建议。
