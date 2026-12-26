---
slug: error-codes/overview
title: About error codes
summary: Error code families, lookup methods, fixed messages, and bilingual descriptions.
category: error_codes
order: 10
updated: 2026-12-26
modules: [help]
relatedErrorCodes: [AUTH_001, RATE_LIMITED, NOT_FOUND, INTERNAL]
---

## What error codes are

Every business error returned by the panel carries a stable error code such as `AUTH_001` or `MIG_007`. Codes combine a family prefix with three digits; the common codes `RATE_LIMITED`, `NOT_FOUND`, and `INTERNAL` belong to the `COMMON` family.

## Families

| Family | Module |
| --- | --- |
| AUTH | Accounts and authentication |
| APP / QD | Apps and one-click deployment |
| CB | Cron and backups |
| CERT / SITE | Site management |
| DBM | Database management |
| DBT | Database tools |
| DK | Docker management |
| ENV | Environment management |
| FILE | File manager |
| FW | Firewall |
| K8S | Kubernetes management |
| MON | Monitoring |
| PANEL | Panel core |
| SVC | Service management |
| TERM | Terminal |
| MIG | Migration |
| COMMON | Cross-module common codes |

## How to look up a code

- In the panel help error code page, filter by family, module, or keyword, or type the code directly.
- On the public error code page, open a link with the code, for example appending `#MIG_007` to the page address.
- Each entry shows both the Chinese and English fixed messages, while the meaning and suggestion follow the current interface language.

## Fixed messages and descriptions

Fixed messages come from the error code registry and match what the panel returns. Meanings, triggers, and suggestions are maintained to help diagnose issues. Keyword filtering searches both Chinese and English fields, so either language finds the same entry.

> Use error codes to locate the problem rather than as the only user-facing message; combine them with the returned text and the [Troubleshooting guide](../troubleshooting/guide).
