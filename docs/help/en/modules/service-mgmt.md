---
slug: modules/service-mgmt
title: Service management
summary: List systemd units, start, stop, or restart services, and read unit logs.
category: module_manual
order: 40
updated: 2026-12-26
modules: [service-mgmt]
relatedErrorCodes: [SVC_]
---

## Module overview

Service management lists local systemd units, starts, stops, restarts, enables, or disables them, and shows unit logs. Results and failure reasons are shown directly on the page.

## Main pages

| Page | Description |
| --- | --- |
| `units` | Units |
| `logs` | Logs |
| `actions` | Start and stop actions |

## Common tasks

1. Double-check the unit name before destructive actions to avoid stopping panel dependencies.
2. Enabling or disabling a unit changes boot behavior, so use it deliberately.
3. When an action fails, inspect the last lines of the unit log first.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `SVC_`. Look up a code on the error codes page for its suggestion.
