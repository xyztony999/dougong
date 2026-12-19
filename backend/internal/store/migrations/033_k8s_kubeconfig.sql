-- 033_k8s_kubeconfig.sql — Kubernetes 接管：管理员粘贴的 kubeconfig 密文。
-- 单行（id 恒为 1）。明文不入库；接口不回显。未粘贴时读本机默认文件，不写此表。

CREATE TABLE IF NOT EXISTS k8s_kubeconfig (
  id         INTEGER  PRIMARY KEY CHECK (id = 1),
  cipher     TEXT     NOT NULL,
  updated_at DATETIME NOT NULL
);
