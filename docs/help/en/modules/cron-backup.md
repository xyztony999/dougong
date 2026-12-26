---
slug: modules/cron-backup
title: Cron and backups
summary: Manage cron tasks, site and database backups, restores, and run history.
category: module_manual
order: 110
updated: 2026-12-26
modules: [cron-backup]
relatedErrorCodes: [CB_]
---

## Module overview

Cron and backups covers scheduled tasks, backup jobs, backup runs, and restores. Targets include local storage, rsync, and S3-compatible storage with retention-based rotation.

## Main pages

| Page | Description |
| --- | --- |
| `tasks` | Scheduled tasks |
| `backup-jobs` | Backup jobs |
| `backup-runs` | Backup runs |
| `restore` | Restore |
| `runs` | Run history |

## Common tasks

1. Restoring requires typing the run ID to confirm, and a pre-restore snapshot is created automatically.
2. Only one restore task runs at a time; details are listed in restore records.
3. mongorestore and psql must be installed locally for MongoDB and PostgreSQL restores.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `CB_`. Look up a code on the error codes page for its suggestion.
