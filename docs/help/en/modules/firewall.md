---
slug: modules/firewall
title: Firewall
summary: Manage ufw / firewalld rules, address lists, port forwarding, geo blocking, and backend status.
category: module_manual
order: 90
updated: 2026-12-26
modules: [firewall]
relatedErrorCodes: [FW_]
---

## Module overview

The firewall page exposes capabilities based on the active backend (ufw or firewalld), covering port rules, address lists, outbound rules, port forwarding, masquerading, ICMP blocking, geo blocking, and application profiles.

## Main pages

| Page | Description |
| --- | --- |
| `rules` | Rules |
| `address-lists` | Address lists |
| `forward` | Port forwarding |
| `geoip` | Geo blocking |
| `backend` | Backend status |

## Common tasks

1. Before changing rules, confirm the current access source and panel port remain reachable.
2. Port forwarding, masquerading, and geo blocking require explicit confirmation.
3. Geo blocking fetches country address tables on demand and caches them, so network access is required.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `FW_`. Look up a code on the error codes page for its suggestion.
