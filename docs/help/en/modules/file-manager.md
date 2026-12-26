---
slug: modules/file-manager
title: File manager
summary: Browse, edit, and upload files with trash, version history, and disk quotas.
category: module_manual
order: 50
updated: 2026-12-26
modules: [file-manager]
relatedErrorCodes: [FILE_]
---

## Module overview

File manager browses and manages files inside managed root directories, with online editing, upload and download, trash, version history, and directory disk quota statistics.

## Main pages

| Page | Description |
| --- | --- |
| `browse` | Browse |
| `editor` | Editor |
| `trash` | Trash |
| `quota` | Disk quota |

## Common tasks

1. Saving an edit keeps an older version that can be viewed, restored, or downloaded from history.
2. Path input only accepts paths inside managed roots; out-of-scope paths are rejected.
3. Disk quota thresholds raise alerts without blocking writes.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `FILE_`. Look up a code on the error codes page for its suggestion.
