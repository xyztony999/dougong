package k8smgmt

import "github.com/dougong/dougong/internal/errcode"

var (
	errK8sNone    = errcode.New("K8S_001", "还没有 kubeconfig")
	errK8sBad     = errcode.New("K8S_002", "kubeconfig 无法使用")
	errK8sAPI     = errcode.New("K8S_003", "集群请求失败")
	errK8sParam   = errcode.New("K8S_004", "参数不合法")
	errK8sMissing = errcode.New("K8S_005", "资源不存在")
)
