---
slug: modules/server-security
title: 服务器安全
summary: 管理 SSH 安全配置与公钥、fail2ban 登录防护、Linux 系统用户与 sudo 授权，以及安全巡检与系统安全更新。
category: module_manual
order: 180
updated: 2026-12-26
modules: [server-security]
relatedErrorCodes: [SEC_]
---

## 模块定位

服务器安全模块用于在面板内完成同机 Linux 服务器的安全配置与巡检：SSH 安全防护、fail2ban 登录防护、系统用户与权限、安全巡检与安全更新。所有写操作仅管理员可执行，需要强确认并写入审计；只读用户可查看状态与配置（敏感内容脱敏）。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `ssh` | SSH 安全防护（端口、root 登录、密码登录等常用安全项与公钥管理） |
| `fail2ban` | 登录防护（安装、sshd jail 参数、封禁列表与日志） |
| `users` | 系统用户（创建、删除、锁定 / 解锁、重置密码） |
| `sudo` | 用户组与 sudo 授权 |
| `check` | 安全巡检与一键修复 |
| `updates` | 系统安全更新 |
| `tasks` | 任务记录（fail2ban 安装、安全更新安装） |

## 常用操作

1. 修改 SSH 配置前先确认当前登录方式；同时关闭密码登录和公钥登录会被防锁死拒绝（SEC_011）。
2. 配置写入前会先备份并执行 `sshd -t` / `visudo -c` 校验，校验或重载失败会自动回滚；回滚失败需人工检查（SEC_010）。
3. fail2ban 安装与系统安全更新以任务方式执行，可在「任务记录」查看逐项结果与输出尾部；不会自动重启系统。
4. 安全巡检中标记为可修复的项目支持一键修复；其他项目会给出风险原因与处理建议。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`SEC_`。遇到问题时先在错误码页面按码查询处理建议。
