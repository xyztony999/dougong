---
slug: quick-start/install
title: Install and first sign-in
summary: Install Dougong on a systemd Linux host, finish the setup wizard, and sign in as the administrator.
category: quick_start
order: 10
updated: 2026-12-26
modules: [panel-core, account-auth]
relatedErrorCodes: [AUTH_001, AUTH_002]
---

## Before you start

- A Linux server with systemd (common Debian, Ubuntu, CentOS, and Rocky releases work).
- An amd64 or arm64 architecture.
- A reachable domain or IP address, for example example.com or 203.0.113.10.

## One-command install

Run the install script as root on the server:

```bash
curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh | sudo bash
```

The script verifies the sha256 checksum first, then verifies the release signature with Sigstore. It tries to install cosign automatically when it is missing. When finished, it prints the panel address.

## First sign-in

1. Open the address printed by the install script in a browser.
2. The first visit opens the setup wizard; set the administrator account and password as prompted.
3. Sign in with the administrator account to see Monitoring, Sites, Databases, Files, and other menus.

> If you forget the administrator password, run `dougong reset-password` on the server. See [CLI and configuration reference](../reference/cli) for all subcommands.

## Next steps

- To get oriented quickly, read [Panel tour](first-panel-tour).
- To add read-only accounts or custom roles, read [Security and permissions](../security/permissions).
- When you see an error code, look it up in [About error codes](../error-codes/overview).
