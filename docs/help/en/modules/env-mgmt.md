---
slug: modules/env-mgmt
title: Environment management
summary: Install and upgrade runtimes, packages, PHP extensions, configuration history, and version checks.
category: module_manual
order: 120
updated: 2026-12-26
modules: [env-mgmt]
relatedErrorCodes: [ENV_]
---

## Module overview

Environment management installs and upgrades common runtimes (including multiple PHP versions and Node.js), packages, and PHP extensions, with dependency trees, package list export, and configuration history.

## Main pages

| Page | Description |
| --- | --- |
| `environments` | Runtimes |
| `packages` | Packages |
| `pecl` | PHP extensions |
| `config-history` | Configuration history |
| `versions` | Version checks |

## Common tasks

1. Batch install or upgrade handles up to 20 packages, one at a time.
2. Removing a version still used by a site or app is blocked.
3. Saving a configuration file keeps a history snapshot for read-only review.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `ENV_`. Look up a code on the error codes page for its suggestion.
