---
slug: faq/common
title: FAQ
summary: Answers to common questions about installation, sign-in, backups, and migration.
category: faq
order: 10
updated: 2027-01-02
modules: [help, panel-core]
relatedErrorCodes: [AUTH_004, AUTH_005, MIG_023]
---

## The browser cannot open the panel after install

Confirm the address and port printed by the installer, then check whether the firewall allows it. If you use a domain, make sure it resolves to this server. For example, open 203.0.113.10 plus the panel port in a browser.

## The account is locked or I forgot the password

Repeated failures temporarily lock the account; wait briefly and try again. If the administrator password is lost, run `dougong reset-password` on the server. For emergency access, `dougong disable-2fa` turns off two-factor authentication.

## Does help content need a network connection

No. In-panel help and the error code catalog ship with the panel and work offline. The public documentation site is a static site that uses the same content source; it is live at `https://dougong.tonyxyz.com` (default domain `https://dougong.pages.dev`).

## Where are backup files stored

Choose local, rsync, or S3-compatible storage when creating a backup job. Run history and restore records appear on the backup page.

## Can migration run outside Linux

Migration requires Linux with systemd; other environments return a not-supported error. Confirm the panel and Baota are on the same machine before migrating.

## Where do I change theme and language

Use the Appearance and Language cards on the settings page; preferences are stored per account. The public site also has its own three-state theme switch and Chinese or English toggle in the top right.

> For more help, see the [Troubleshooting guide](../troubleshooting/guide) or the module pages linked from [Help and documentation](../modules/help).
