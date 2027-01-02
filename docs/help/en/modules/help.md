---
slug: modules/help
title: Help and documentation
summary: Built-in help, local search, error code reference, and the public documentation site.
category: module_manual
order: 170
updated: 2027-01-02
modules: [help]
relatedErrorCodes: [AUTH_001, RATE_LIMITED]
---

## Module overview

Help and documentation provides offline in-panel help: document reading, local search, and error code lookup. The same content source also builds an independent public static site. The public site is live at `https://dougong.tonyxyz.com` (default domain `https://dougong.pages.dev`). Help pages are read-only, do not write audit logs, and never collect search terms.

## Main pages

| Page | Description |
| --- | --- |
| `home` | Help home |
| `docs` | Document reading |
| `search` | Help search |
| `error-codes` | Error code lookup |
| `site` | Public documentation site |

## Common tasks

1. Help data ships with each panel version and works offline.
2. Results are ranked by score, with exact error code matches first.
3. The public site supports three theme states and Chinese/English switching; it is live at `https://dougong.tonyxyz.com` (default domain `https://dougong.pages.dev`).

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `AUTH_001`, `RATE_LIMITED`. Look up a code on the error codes page for its suggestion.
