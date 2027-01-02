---
slug: modules/app-mgmt
title: Apps and one-click deployment
summary: Host Python and Node apps, manage one-click deployment templates, deployed apps, and backups.
category: module_manual
order: 140
updated: 2026-12-26
modules: [app-mgmt]
relatedErrorCodes: [APP_, QD_]
---

## Module overview

Apps and one-click deployment covers application hosting (Python and Node projects, dependencies, environment variables, health checks, service and site links) and one-click deployment (built-in and custom templates, deployed app configuration, upgrades, and backups).

## Main pages

| Page | Description |
| --- | --- |
| `apps` | Apps |
| `deps` | Dependencies |
| `params` | Parameters and commands |
| `health` | Health checks |
| `logs` | App logs |
| `deploy-apps` | Deployed apps |
| `deploy-templates` | Deployment templates |

## Common tasks

1. Only one task per app may run at a time; wait for completion before starting another.
2. Custom templates are checked for syntax and guard rules before saving.
3. Deployed app upgrades and backups create task records tracked in the task list.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `APP_`, `QD_`. Look up a code on the error codes page for its suggestion.
