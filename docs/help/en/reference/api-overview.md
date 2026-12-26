---
slug: reference/api-overview
title: API conventions
summary: Common response envelope, authentication, pagination, and error code semantics.
category: reference
order: 30
updated: 2026-12-26
modules: [panel-core]
relatedErrorCodes: [AUTH_001, RATE_LIMITED, NOT_FOUND, INTERNAL]
---

## Response envelope

Panel APIs return a JSON object:

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

On success `code` is the number `0`; on failure `code` is an error code string such as `AUTH_001`, `message` is a readable explanation in the current language, and `data` may carry field errors or extra context.

## Authentication and sessions

- A successful sign-in establishes an HttpOnly Cookie session.
- Change requests must carry a CSRF token.
- Missing sign-in returns `AUTH_001`, an expired session returns `AUTH_002`, and insufficient permission returns `AUTH_008`.

## Pagination and parameters

- List APIs use `page` and `pageSize`, with `page` starting at 1.
- The default page size is 20 and the maximum is 100; out-of-range values return a parameter error.
- Time fields use UTC RFC3339 strings.

## Rate limiting

Global middleware limits request frequency per source; excessive requests return `RATE_LIMITED` with a retry delay in the response header.

> For module paths and error code tables, see the matching [Module manual](../modules/panel-core); full error meanings are available in the in-panel help filtered by family.
