---
slug: modules/k8s-mgmt
title: Kubernetes management
summary: Adopt the local cluster and inspect namespaces, Deployments, Pods, and logs.
category: module_manual
order: 150
updated: 2026-12-26
modules: [k8s-mgmt]
relatedErrorCodes: [K8S_]
---

## Module overview

Kubernetes management adopts an existing local cluster, shows namespaces, Deployments, and Pods, reads Pod logs, and supports controlled actions such as scaling, restart, and Pod deletion.

## Main pages

| Page | Description |
| --- | --- |
| `namespaces` | Namespaces |
| `deployments` | Deployments |
| `pods` | Pods |
| `logs` | Logs |
| `config` | Cluster configuration |

## Common tasks

1. Cluster configuration comes from the local kubeconfig; check cluster health if it is unreachable.
2. Confirm a workload can recover before deleting a Pod.
3. Namespace and resource lists are queried live from the current cluster.

## Related topics

- Installation and first sign-in are covered in [Install and first sign-in](../quick-start/install).
- Error meanings and filtering are covered in [About error codes](../error-codes/overview).
- Commands and configuration keys are in the [CLI reference](../reference/cli).
- Security boundaries and role permissions are in [Security and permissions](../security/permissions).

> Related error codes: `K8S_`. Look up a code on the error codes page for its suggestion.
