---
slug: reference/configuration
title: Configuration reference
summary: Panel configuration keys, default behavior, and how changes take effect.
category: reference
order: 20
updated: 2026-12-26
modules: [panel-core]
relatedErrorCodes: [PANEL_]
---

## Configuration sources

Panel configuration comes from a configuration file and runtime settings: the file provides startup parameters, while the settings page exposes panel items editable online. Configuration is validated once at startup; invalid values stop the panel and report the reason.

## Common keys

| Key | Description |
| --- | --- |
| `panel.lang` | Default interface language, supporting zh-CN and en-US |
| `update.api_base_url` | Base address for update checks; https only |
| `update.download_base_url` | Base address for update downloads; https only |
| `sites.apache_bin` | Apache executable path, auto-detected when unset |
| `sites.apache_conf_root` | Apache configuration root, auto-detected when unset |
| `sites.caddy_bin` | Caddy executable path, auto-detected when unset |
| `sites.caddy_conf_root` | Caddy configuration root, auto-detected when unset |
| `cron.mongorestore_bin` | mongorestore executable path, auto-detected when unset |
| `cron.psql_bin` | psql executable path, auto-detected when unset |
| `firewall.geoip_base_url` | Source for geo-blocking address tables; defaults when unset |

## How to change

1. Back up the configuration file before editing and confirm a restart window.
2. Restart the panel service so startup configuration takes effect.
3. Online settings apply immediately after saving and are recorded in the audit log.

> Mirror addresses must use https; example.com is a safe example host. Missing keys fall back to defaults or auto-detection.
