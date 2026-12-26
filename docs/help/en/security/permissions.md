---
slug: security/permissions
title: Security and permissions
summary: Roles and permissions, sessions and audit, release signature verification, and link and example rules.
category: security
order: 10
updated: 2026-12-26
modules: [account-auth, panel-core]
relatedErrorCodes: [AUTH_008, AUTH_020, RATE_LIMITED]
---

## Roles and permissions

The panel ships with administrator and read-only roles and supports custom roles:

- Administrators have every permission, including reserved ones such as certificate export, container terminals, and online updates.
- Read-only users can inspect pages and data but cannot perform change operations.
- Custom roles combine permission keys freely, up to 50 roles. Built-in roles cannot be edited or deleted, and a role still used by users cannot be deleted.

## Sessions and audit

A successful sign-in uses an HttpOnly Cookie session, and change requests check a CSRF token. Every change operation is written to the audit log with source, result, and object. Global rate limiting returns `RATE_LIMITED` when requests are too frequent.

## Release signature verification

The install script verifies sha256 first, then the Sigstore release signature. The certificate identity comes from the release workflow `https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/v0.8.1` and the issuer is `https://token.actions.githubusercontent.com`. Only when the verification tool cannot be installed, set `DOUGONG_SKIP_SIGSTORE=1` explicitly to skip the signature check; sha256 is still verified.

## Links and examples

Documents and examples use only example.com and 203.0.113.10 as placeholder addresses; external links are limited to public repository links and release-related hosts. Help content contains no real server details, credentials, or private keys.

> Error code `AUTH_008` means insufficient permission; see [About error codes](../error-codes/overview) for guidance.
