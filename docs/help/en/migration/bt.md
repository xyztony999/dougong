---
slug: migration/bt
title: Baota migration guide
summary: Migrate sites, databases, cron jobs, and firewall rules from Baota to Dougong, including rollback, switch, and cleanup.
category: migration
order: 10
updated: 2026-12-26
modules: [migration]
relatedErrorCodes: [MIG_]
---

## Before you start

- Confirm the Dougong panel and Baota panel run on the same Linux server with systemd.
- Migration does not rewrite Baota files or copy database data directories; a pre-migration snapshot is created automatically.
- Only one migration task can run at a time; do not start another while one is in progress.

## Web workflow

1. Open Migration preview and wait for the read-only scan of the four object categories.
2. Review the three feasibility categories (migratable, manual, not migratable) and the suggested order, then select items.
3. Enter the confirmation text and submit the task. It creates the pre-migration snapshot first, then calls each module to register adopted objects in stages.
4. Track progress on the migration tasks page; to undo a successful task, start a rollback.

## Command-line channel

The installed binary provides `dougong migrate-bt` for direct server terminal use:

```bash
dougong migrate-bt scan
dougong migrate-bt preview
dougong migrate-bt apply -yes
dougong migrate-bt status
dougong migrate-bt rollback -yes
dougong migrate-bt standard-switch list
dougong migrate-bt cleanup -confirm <confirmation phrase>
dougong migrate-bt cleanup-restore
```

- Read commands work while the panel service is running. Write commands require explicit confirmation options; missing options execute nothing and exit with code 2.
- The CLI shares the task ledger, state machine, global mutual exclusion, and audit log with the panel; audit source is cli.
- `-json` prints machine-readable output, and `-config <path>` selects a configuration path.

## Standard-version switch and cleanup

- The standard-version switch moves an adopted Baota service to the distribution standard package and rolls back automatically on failure; rollback can optionally uninstall the standard package.
- Cleanup keeps items by default and moves them to a quarantine directory instead of deleting them, with a restore action. Protected service and data directories are never touched.
- Unmigrated dependencies block cleanup until they are migrated or resolved.

## Error code quick reference

| Code | Fixed message | Suggestion |
| --- | --- | --- |
| `MIG_001` | Invalid parameters | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_002` | The migration item has changed; refresh the preview | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_003` | The selected migration items cannot be migrated; refresh the preview and try again | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_004` | Another migration task is already in progress; wait for it to finish | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_005` | Migration task not found | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_006` | The current task state does not allow this operation | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_007` | Pre-migration backup failed | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_008` | Migration execution failed | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_009` | Migration rollback failed | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_010` | Switching to the standard version is not supported for this target | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_011` | The standard-version switch requires manual handling before it can run | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_012` | Standard-version switch failed | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_013` | The target service is not registered as a standard version | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_014` | This service has changes that cannot be rolled back automatically; follow the manual guidance | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_015` | Standard-version switch rollback failed | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_016` | Unmigrated dependencies block cleanup | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_017` | The confirmation text does not match the server confirmation phrase | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_018` | The selected cleanup items cannot be cleaned; refresh the cleanup preview and try again | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_019` | Failed to clean up Baota leftovers | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_020` | The quarantine directory or cleanup manifest is unavailable; restore is not possible | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_021` | The restore target path conflicts or is not writable | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_022` | Cleanup restore failed | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_023` | Migration is not supported on this environment (Linux with systemd is required) | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_024` | Failed to scan the migration source | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_025` | The quarantine directory is unavailable | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |
| `MIG_026` | The pre-migration snapshot is incomplete; rollback is not possible | Refresh the preview and confirm the task and snapshot state as indicated, then retry; follow manual guidance first when required. |

> More steps are in the [Troubleshooting guide](../troubleshooting/guide); command options are in the [CLI reference](../reference/cli).
