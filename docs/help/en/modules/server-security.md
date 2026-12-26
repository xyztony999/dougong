---
slug: modules/server-security
title: Server security
summary: Manage SSH settings and keys, fail2ban, Linux users and sudo, plus security checks and updates.
category: module_manual
order: 180
updated: 2026-12-26
modules: [server-security]
relatedErrorCodes: [SEC_]
---

## Module overview

The Server security module covers security configuration and inspection for the local Linux server from within the panel: SSH protection, fail2ban login protection, system users and permissions, security checks, and security updates. Write operations are admin-only, require explicit confirmation, and are audited; read-only users can view status and configuration with sensitive fields masked.

## Main pages

| Page | Description |
| --- | --- |
| `ssh` | SSH protection (port, root login, password login, and SSH key management) |
| `fail2ban` | Login protection (installation, sshd jail parameters, ban list, and logs) |
| `users` | System users (create, delete, lock / unlock, reset password) |
| `sudo` | User groups and sudo grants |
| `check` | Security checks and one-click fixes |
| `updates` | System security updates |
| `tasks` | Task history (fail2ban installation and security update installation) |

## Common tasks

1. Confirm your current sign-in method before editing SSH settings; disabling both password and public-key login is refused to prevent lockout (SEC_011).
2. Configuration writes run a backup and validation (`sshd -t` / `visudo -c`) first, and roll back automatically if validation or reload fails; a failed rollback needs manual inspection (SEC_010).
3. fail2ban installation and security updates run as tasks; review per-item results and the output tail on the Tasks tab. The system is never rebooted automatically.
4. Items marked fixable in the security check support one-click fixing; other items report the risk reason and guidance.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `SEC_`. Look up a code on the error codes page for its suggestion.
