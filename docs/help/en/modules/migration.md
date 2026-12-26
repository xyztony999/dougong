---
slug: modules/migration
title: Migration
summary: Migrate sites, databases, cron jobs, and firewall rules from Baota with rollback, switch, and cleanup.
category: module_manual
order: 160
updated: 2026-12-26
modules: [migration]
relatedErrorCodes: [MIG_]
---

## Module overview

Migration scans Baota leftovers read-only, previews feasibility, migrates selected items with a pre-migration backup, tracks tasks and rollback, and optionally switches to standard packages or cleans up leftovers; it also provides the `dougong migrate-bt` CLI channel.

## Main pages

| Page | Description |
| --- | --- |
| `preview` | Migration preview |
| `tasks` | Migration tasks |
| `switch` | Standard-version switch |
| `cleanup` | Leftover cleanup |
| `cli` | Command line |

## Common tasks

1. Refresh the preview first and confirm the feasibility categories and order.
2. Only one migration task runs at a time; a failed backup blocks execution.
3. Cleanup keeps items by default, moves instead of deleting, and can restore from the quarantine directory.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `MIG_`. Look up a code on the error codes page for its suggestion.
