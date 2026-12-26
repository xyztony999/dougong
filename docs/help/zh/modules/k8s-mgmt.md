---
slug: modules/k8s-mgmt
title: Kubernetes 管理
summary: 接管本机集群，查看命名空间、Deployment、Pod 与日志。
category: module_manual
order: 150
updated: 2026-12-26
modules: [k8s-mgmt]
relatedErrorCodes: [K8S_]
---

## 模块定位

Kubernetes 管理接管本机已有集群，只读查看命名空间、Deployment 与 Pod 状态，读取 Pod 日志并支持缩放、重启与删除 Pod 等受控操作。

## 主要页面

| 页面 | 说明 |
| --- | --- |
| `namespaces` | 命名空间 |
| `deployments` | Deployment |
| `pods` | Pod |
| `logs` | 日志 |
| `config` | 集群配置 |

## 常用操作

1. 集群配置来自本机 kubeconfig，无法连通时先检查集群状态。
2. 删除 Pod 前确认工作负载有副本可恢复。
3. 命名空间与资源列表按当前集群实时查询。

## 相关说明

- 安装与首次登录见 [安装与首次登录](../quick-start/install)。
- 错误码含义与筛选方式见 [错误码大全说明](../error-codes/overview)。
- 命令行与配置项见 [CLI 命令参考](../reference/cli)。
- 安全边界与角色权限见 [安全与权限](../security/permissions)。

> 相关错误码：`K8S_`。遇到问题时先在错误码页面按码查询处理建议。
