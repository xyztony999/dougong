---
slug: modules/account-auth
title: Accounts and authentication
summary: Sign-in, setup wizard, users, sessions, roles, permissions, and audit logs.
category: module_manual
order: 10
updated: 2026-12-26
modules: [account-auth]
relatedErrorCodes: [AUTH_, RATE_LIMITED]
---

## Module overview

Accounts and authentication covers panel sign-in sessions, built-in and custom roles, permission keys, and change auditing. Unauthenticated visits are redirected to the sign-in page, and expired sessions require signing in again.

## Main pages

| Page | Description |
| --- | --- |
| `login` | Sign in |
| `init-wizard` | Setup wizard |
| `users` | Users |
| `sessions` | Sessions |
| `audit-logs` | Audit logs |
| `profile` | Profile |
| `roles` | Roles |

## Common tasks

1. Complete the setup wizard first to create the administrator, then add read-only users or custom roles.
2. Up to 50 custom roles are supported; permission changes take effect immediately and are audited.
3. Repeated failed sign-in attempts temporarily lock the account; wait briefly before trying again.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `AUTH_`, `RATE_LIMITED`. Look up a code on the error codes page for its suggestion.
