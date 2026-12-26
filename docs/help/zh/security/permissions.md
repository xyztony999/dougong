---
slug: security/permissions
title: 安全与权限
summary: 角色与权限模型、会话与审计、发布签名校验以及外链与示例规范。
category: security
order: 10
updated: 2026-12-26
modules: [account-auth, panel-core]
relatedErrorCodes: [AUTH_008, AUTH_020, RATE_LIMITED]
---

## 角色与权限

面板内置管理员与只读用户两种角色，并支持创建自定义角色：

- 管理员拥有全部权限，包括证书导出、容器终端、在线更新等保留权限。
- 只读用户可以查看页面与数据，不能执行变更操作。
- 自定义角色按权限键自由组合，最多 50 个；内置角色不可修改或删除，仍被用户使用的角色不可删除。

## 会话与审计

登录成功后使用 HttpOnly Cookie 维持会话，修改类请求校验 CSRF 令牌。所有变更操作写入审计日志，记录来源、结果与对象。面板全局限流会在访问过频时返回 `RATE_LIMITED`。

## 发布签名校验

安装脚本默认先校验 sha256，再用 Sigstore 校验发布签名。签名证书身份来自发布工作流 `https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.8.1`，颁发方为 `https://token.actions.githubusercontent.com`。仅在无法安装校验工具时，才显式设置 `DOUGONG_SKIP_SIGSTORE=1` 跳过签名校验，此时 sha256 仍会校验。

## 外链与示例规范

文档与示例只使用 example.com 与 203.0.113.10 作为示例地址；外部链接仅允许仓库内公开链接与发布相关主机。帮助内容不包含任何真实服务器信息、凭据或私钥。

> 账号相关错误码例如 `AUTH_008` 表示权限不足，可参考 [错误码大全说明](../error-codes/overview) 查看处理建议。
