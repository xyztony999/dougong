---
slug: modules/terminal
title: Terminal
summary: Browser terminal sessions for host and container targets with audit trails and reconnect.
category: module_manual
order: 80
updated: 2026-12-26
modules: [terminal]
relatedErrorCodes: [TERM_]
---

## Module overview

The terminal provides browser sessions backed by xterm.js and PTY for the host or managed containers. Session creation, close, and command activity are audited, and disconnected sessions can be reopened.

## Main pages

| Page | Description |
| --- | --- |
| `session` | Session |
| `history` | Session history |

## Common tasks

1. Confirm no interactive command is running before closing a tab.
2. When a target is unavailable, verify the container or host state first.
3. Container terminals are a reserved permission available to the built-in administrator only.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `TERM_`. Look up a code on the error codes page for its suggestion.
