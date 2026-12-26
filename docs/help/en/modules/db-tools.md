---
slug: modules/db-tools
title: Database tools
summary: Deploy phpMyAdmin and mongo-express and open them through a controlled access entry.
category: module_manual
order: 130
updated: 2026-12-26
modules: [db-tools]
relatedErrorCodes: [DBT_]
---

## Module overview

Database tools deploys and opens web tools such as phpMyAdmin and mongo-express through time-limited verified access entries; deployment task status is listed in tasks.

## Main pages

| Page | Description |
| --- | --- |
| `tools` | Tools |
| `access` | Access entry |
| `tasks` | Deployment tasks |

## Common tasks

1. Tool access requires an access-entry check first; reopen the entry if it expires.
2. When deployment fails, inspect the task details for output and dependency hints.
3. Tool access is controlled by permission keys and visible only to authorized accounts.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `DBT_`. Look up a code on the error codes page for its suggestion.
