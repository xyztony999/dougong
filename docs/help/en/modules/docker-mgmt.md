---
slug: modules/docker-mgmt
title: Docker management
summary: Manage Docker containers, images, volumes, networks, Compose projects, and deployed apps.
category: module_manual
order: 100
updated: 2026-12-26
modules: [docker-mgmt]
relatedErrorCodes: [DK_]
---

## Module overview

Docker management adopts existing local Docker resources, covering containers, images, volumes, networks, Compose projects, container logs, terminals, image builds, and image pulls.

## Main pages

| Page | Description |
| --- | --- |
| `containers` | Containers |
| `images` | Images |
| `volumes` | Volumes |
| `networks` | Networks |
| `compose` | Compose projects |
| `apps` | Apps |
| `build` | Image build |

## Common tasks

1. Confirm no container still uses a volume or network before deleting it.
2. Stopped Compose projects remain listed so you can delete them explicitly.
3. Container terminals and some write actions are controlled by permission keys.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `DK_`. Look up a code on the error codes page for its suggestion.
