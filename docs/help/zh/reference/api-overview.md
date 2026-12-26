---
slug: reference/api-overview
title: 接口约定
summary: 面板接口的统一响应包络、认证方式、分页参数与错误码语义。
category: reference
order: 30
updated: 2026-12-26
modules: [panel-core]
relatedErrorCodes: [AUTH_001, RATE_LIMITED, NOT_FOUND, INTERNAL]
---

## 响应包络

面板接口统一返回 JSON 对象：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

成功时 `code` 为数字 `0`；失败时 `code` 为错误码字符串，例如 `AUTH_001`，`message` 为当前语言的用户可读说明，`data` 可附带字段级错误或补充信息。

## 认证与会话

- 登录成功后使用 HttpOnly Cookie 维持会话。
- 修改类请求需要携带 CSRF 令牌。
- 未登录返回 `AUTH_001`，会话过期返回 `AUTH_002`，权限不足返回 `AUTH_008`。

## 分页与参数

- 列表接口使用 `page` 与 `pageSize` 查询参数，`page` 从 1 开始。
- 默认每页 20 条，上限 100，越界由接口返回参数错误。
- 时间字段以 UTC RFC3339 字符串传输。

## 频率限制

全局中间件按来源限制请求频率，超过限制返回 `RATE_LIMITED` 并在响应头中给出重试等待时间。

> 每个模块的接口路径与错误码说明见对应的 [功能手册](../modules/panel-core)；错误码的完整释义可在面板帮助中按码族筛选。
