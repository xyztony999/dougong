---
slug: reference/cli
title: CLI reference
summary: Command-line subcommands, exit codes, and common usage for the Dougong binary.
category: reference
order: 10
updated: 2026-12-26
modules: [panel-core, migration]
relatedErrorCodes: [AUTH_012, AUTH_001]
---

## Invocation

The installed command is `dougong` and is run directly on the server:

```bash
dougong <subcommand> [options]
```

## Common subcommands

| Subcommand | Purpose |
| --- | --- |
| `status` | Show panel status and listen address |
| `info` | Show version, data directory, and configuration summary |
| `version` | Print version and build information |
| `init -username admin` | Initialize the administrator without a browser |
| `reset-password` | Reset the administrator password |
| `rename-user` | Rename a user |
| `unbind-domain` | Remove the panel domain binding |
| `disable-2fa` | Emergency disable of two-factor authentication |
| `visit-urls` | Print panel access addresses |
| `https-off` | Disable panel HTTPS |
| `cert-detach` | Detach the panel certificate |
| `migrations-list` | List database migrations |
| `update-guard` | Check or clear the update guard |
| `set-port` | Set the panel listen port |
| `entrypath` | Set or disable the secure entry path |
| `service` | Manage the panel systemd service |
| `migrate-bt` | Command-line channel for Baota migration |

## Migration CLI

`dougong migrate-bt` provides eight subcommands: `scan`, `preview`, `apply`, `rollback`, `status`, `standard-switch`, `cleanup`, and `cleanup-restore`. Write commands require explicit confirmation options; see [Migration guide](../migration/bt) for details and error codes.

## Exit codes

- `0`: success.
- `1`: execution or business failure; output includes the error code and reason.
- `2`: usage or parameter validation failure, such as a missing required or confirmation option.

> Every subcommand accepts `-config <path>` to point at a configuration file. For emergency recovery, start with the [Troubleshooting guide](../troubleshooting/guide).
