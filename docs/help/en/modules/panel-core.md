---
slug: modules/panel-core
title: Panel core
summary: Panel settings, appearance themes, interface language, panel certificate, updates, and CLI entry points.
category: module_manual
order: 20
updated: 2026-12-26
modules: [panel-core]
relatedErrorCodes: [PANEL_, AUTH_008]
---

## Module overview

Panel core provides global settings, appearance and language preferences, the panel certificate, online update switches, and command-line entry points. Most preferences are stored per account, while global items live in panel configuration.

## Main pages

| Page | Description |
| --- | --- |
| `settings` | Settings |
| `about` | About |
| `appearance` | Appearance |
| `language` | Language |
| `updates` | Online update |
| `cert` | Panel certificate |
| `cli` | Command line |

## Common tasks

1. Theme and interface language are stored per account and apply immediately without reloading.
2. Online update is off by default; enable both update check and online update to use it.
3. The CLI supports status, password reset, entry-path updates, and emergency rescue subcommands.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `PANEL_`, `AUTH_008`. Look up a code on the error codes page for its suggestion.
