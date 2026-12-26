package k8smgmt

import "github.com/dougong/dougong/backend/internal/errcode"

var (
	errK8sNone    = errcode.New("K8S_001", "还没有 kubeconfig", "No kubeconfig yet")
	errK8sBad     = errcode.New("K8S_002", "kubeconfig 无法使用", "kubeconfig cannot be used")
	errK8sAPI     = errcode.New("K8S_003", "集群请求失败", "Cluster request failed")
	errK8sParam   = errcode.New("K8S_004", "参数不合法", "Invalid parameters")
	errK8sMissing = errcode.New("K8S_005", "资源不存在", "Resource not found")
)
