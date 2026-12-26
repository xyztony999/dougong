---
slug: modules/database-mgmt
title: Database management
summary: Manage MySQL/MariaDB, Redis, MongoDB, and PostgreSQL instances, objects, users, and backups.
category: module_manual
order: 70
updated: 2026-12-26
modules: [database-mgmt]
relatedErrorCodes: [DBM_]
---

## Module overview

Database management discovers and adopts local database instances, manages databases, tables, users, and permissions, browses keys and documents, and runs controlled SQL or backup operations.

## Main pages

| Page | Description |
| --- | --- |
| `instances` | Instances |
| `mysql` | MySQL / MariaDB |
| `redis` | Redis |
| `mongo` | MongoDB |
| `postgres` | PostgreSQL |
| `backups` | Backups |

## Common tasks

1. Confirm the instance and object names before dropping objects or changing privileges.
2. The SQL workbench runs one statement at a time and returns at most 1000 rows.
3. Instance credentials are encrypted and never shown; failed checks return a diagnostic direction.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `DBM_`. Look up a code on the error codes page for its suggestion.
