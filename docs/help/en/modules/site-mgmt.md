---
slug: modules/site-mgmt
title: Site management
summary: Sites, certificate issuance and deployment, PHP-FPM pools, Apache / Caddy, and logs.
category: module_manual
order: 60
updated: 2026-12-26
modules: [site-mgmt]
relatedErrorCodes: [SITE_, CERT_]
---

## Module overview

Site management handles site import, configuration editing, certificate issuance and deployment, security headers, TLS options, PHP-FPM pools, and site logs. Configuration is validated before saving and rolled back on failure.

## Main pages

| Page | Description |
| --- | --- |
| `sites` | Sites |
| `source-editor` | Configuration editor |
| `certificates` | Certificates |
| `php-pools` | PHP-FPM pools |
| `logs` | Site logs |

## Common tasks

1. Review the current site topology before editing; failed saves roll back and show validation output.
2. Certificate export bundles the certificate and private key; only the built-in administrator can run it and it is audited.
3. Apache and Caddy sites apply to sites created by the panel; existing nginx sites are not migrated automatically.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `SITE_`, `CERT_`. Look up a code on the error codes page for its suggestion.
