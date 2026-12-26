---
slug: modules/monitoring
title: Monitoring
summary: CPU, memory, disk, network, and load trends, history, alert rules, and notification channels.
category: module_manual
order: 30
updated: 2026-12-26
modules: [monitoring]
relatedErrorCodes: [MON_]
---

## Module overview

Monitoring collects host and process metrics, provides live overview and stored history, and lets you configure threshold alert rules and notification channels. Retention days and downsampling are adjustable in history settings.

## Main pages

| Page | Description |
| --- | --- |
| `overview` | Overview |
| `history` | History |
| `alerts` | Alert rules |
| `notify-channels` | Notification channels |

## Common tasks

1. History supports 7 days, 30 days, and custom ranges with automatic downsampling for long windows.
2. Up to 10 notification channels are supported; saved secrets are never shown again.
3. Failed notifications are retried and recorded without affecting the alert itself.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `MON_`. Look up a code on the error codes page for its suggestion.
