---
slug: troubleshooting/guide
title: Troubleshooting guide
summary: How to diagnose panel access, site configuration failures, backup failures, and blocked migrations.
category: troubleshooting
order: 10
updated: 2026-12-26
modules: [panel-core, site-mgmt, cron-backup, migration]
relatedErrorCodes: [SITE_, CB_, MIG_]
---

## The panel is unreachable

1. Run `dougong status` on the server to check service state and listen address.
2. Run `dougong visit-urls` to confirm the current address and whether a secure entry path or domain binding is active.
3. Check that the firewall allows the panel port and that no rule blocks your current source.

## Saving site configuration fails

Site configuration is syntax-checked before saving; a failed save rolls back and shows validation output. Fix the reported line numbers or review the latest backup in the editor, then save again.

## Backup fails

- Check that the backup target is writable and has enough free space.
- Database backups rely on local client programs; confirm the matching client is installed and runnable from the command line.
- Inspect the output tail in the backup run record and work through the failing stage.

## Migration is blocked

Refresh the migration preview first. If the page reports unmigrated dependencies, an incomplete pre-migration snapshot, or an unsupported environment, resolve each reason and preview again. To roll back, use the rollback action in migration tasks after confirming the snapshot is complete.

```bash
dougong status
dougong migrate-bt status
```

> Look up each error code on the error codes page for its suggestion, or open the matching [Module manual](../modules/panel-core).
