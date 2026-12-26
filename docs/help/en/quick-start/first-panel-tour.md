---
slug: quick-start/first-panel-tour
title: Panel tour
summary: Browse the main Dougong panel menus and pages by module to find everyday operations.
category: quick_start
order: 20
updated: 2026-12-26
modules: [panel-core, help]
relatedErrorCodes: [PANEL_, AUTH_008]
---

## Layout

The left side lists modules, the top bar shows the current page title, language switch, and light or dark theme switch, and the main area renders the current page. All change operations are written to the audit log.

## Main modules

| Module | Entry | What it does |
| --- | --- | --- |
| Monitoring | [Monitoring](../modules/monitoring) | Host metrics, history, and alerts |
| Service management | [Service management](../modules/service-mgmt) | Start, stop, and inspect systemd units |
| Site management | [Site management](../modules/site-mgmt) | Sites, certificates, PHP-FPM pools, and logs |
| Database management | [Database management](../modules/database-mgmt) | MySQL, Redis, MongoDB, PostgreSQL |
| Docker management | [Docker management](../modules/docker-mgmt) | Containers, images, Compose, and deployment |
| File manager | [File manager](../modules/file-manager) | Browse, edit, trash, and quotas |
| Cron and backups | [Cron and backups](../modules/cron-backup) | Cron, backups, restores, and run history |
| Environment management | [Environment management](../modules/env-mgmt) | Runtimes, packages, and PHP extensions |
| Firewall | [Firewall](../modules/firewall) | Rules, address lists, and geo blocking |
| Terminal | [Terminal](../modules/terminal) | Browser terminal sessions |
| Accounts and authentication | [Accounts and authentication](../modules/account-auth) | Users, roles, permissions, and audit |
| Migration | [Migration](../modules/migration) | Baota migration, rollback, and cleanup |
| Help and documentation | [Help and documentation](../modules/help) | Built-in help, search, and error codes |

## Common entry points

- The top right switches interface language and light or dark theme; preferences are stored per account.
- Help in the top bar opens in-panel help, where documents and error codes are searchable offline.
- For the complete error code catalog, see [About error codes](../error-codes/overview).

## Suggested first setup

1. Create read-only users or custom roles in [Accounts and authentication](../modules/account-auth).
2. Configure notification channels in [Monitoring](../modules/monitoring).
3. Create your first backup in [Cron and backups](../modules/cron-backup).
