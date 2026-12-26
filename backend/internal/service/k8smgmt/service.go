package k8smgmt

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// 命名空间是 DNS 标签；工作负载和 Pod 名是 DNS 子域。
var (
	k8sLabelRe = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	k8sNameRe  = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`)
)

const (
	maxReplicas = 100
	// DefaultTail 是日志尾部缺省行数。
	DefaultTail = 200
	maxTail     = 2000
)

// ChangeAudit 是变更审计。nil 时不记。
type ChangeAudit interface {
	Record(ctx context.Context, e audit.Entry) error
}

// Status 是连接状态。不含 kubeconfig 正文、证书或 token。
type Status struct {
	Configured bool   `json:"configured"`
	Source     string `json:"source"`
	Server     string `json:"server"`
	Context    string `json:"context"`
}

// NamespaceItem 命名空间。
type NamespaceItem struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// DeploymentItem 工作负载（只列 Deployment）。
type DeploymentItem struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Replicas  int    `json:"replicas"`
	Ready     int    `json:"ready"`
	Image     string `json:"image"`
}

// PodItem Pod。
type PodItem struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Phase     string `json:"phase"`
	Ready     string `json:"ready"`
	Node      string `json:"node"`
	Restarts  int    `json:"restarts"`
}

// NameList 通用列表。
type NameList[T any] struct {
	Items []T `json:"items"`
}

// LogTail Pod 日志尾部。
type LogTail struct {
	Namespace string   `json:"namespace"`
	Name      string   `json:"name"`
	Lines     []string `json:"lines"`
}

// ScaleRequest 调整副本。Replicas 用指针，以便和「没填」区分。
type ScaleRequest struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Replicas  *int   `json:"replicas"`
}

// ScaleResult 调整结果。
type ScaleResult struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Replicas  int    `json:"replicas"`
}

// RestartRequest 滚动重启。
type RestartRequest struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

// RestartResult 滚动重启结果。
type RestartResult struct {
	Namespace   string `json:"namespace"`
	Name        string `json:"name"`
	RestartedAt string `json:"restartedAt"`
}

// DeletePodRequest 删除 Pod。
type DeletePodRequest struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

// DeletePodResult 删除结果。
type DeletePodResult struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Deleted   bool   `json:"deleted"`
}

// Service 接管已有集群。不安装集群，不应用任意 YAML。
type Service struct {
	db         *sql.DB
	vault      *vault
	audit      ChangeAudit
	candidates func() []string
}

// New 打开密钥并准备访问。表 k8s_kubeconfig 由迁移 033 建立。
func New(db *sql.DB, dataDir string, audit ChangeAudit) (*Service, error) {
	v, err := openVault(dataDir)
	if err != nil {
		return nil, err
	}
	return &Service{db: db, vault: v, audit: audit, candidates: defaultKubeconfigCandidates}, nil
}

// SetFileCandidates 测试缝：替换默认 kubeconfig 文件搜索路径。
func (s *Service) SetFileCandidates(paths []string) {
	copied := append([]string(nil), paths...)
	s.candidates = func() []string { return copied }
}

func defaultKubeconfigCandidates() []string {
	var out []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, filepath.Join(home, ".kube", "config"))
	}
	const rootConfig = "/root/.kube/config"
	for _, p := range out {
		if p == rootConfig {
			return out
		}
	}
	return append(out, rootConfig)
}

// Status 查看用的是粘贴内容还是本机文件。粘贴内容不回显。
func (s *Service) Status(ctx context.Context) (*Status, error) {
	cfg, source, err := s.load(ctx)
	if err != nil {
		var ec *errcode.Error
		if errors.As(err, &ec) && ec.Symbol() == errK8sNone.Symbol() {
			return &Status{Configured: false, Source: "none"}, nil
		}
		return nil, err
	}
	return &Status{Configured: true, Source: source, Server: cfg.server, Context: cfg.contextName}, nil
}

// Save 加密保存粘贴的 kubeconfig。响应只有连接状态。
func (s *Service) Save(ctx context.Context, actor *authsvc.Identity, raw string) (*Status, error) {
	cfg, err := parseKubeconfig(raw)
	if err != nil {
		return nil, err
	}
	cipher, err := s.vault.Encrypt(raw)
	if err != nil {
		return nil, fmt.Errorf("k8smgmt: encrypt: %w", err)
	}
	if err := s.writeCipher(ctx, cipher); err != nil {
		return nil, err
	}
	st := &Status{Configured: true, Source: "stored", Server: cfg.server, Context: cfg.contextName}
	s.auditChange(ctx, actor, "k8s_config_save", "k8s_cluster", cfg.server, map[string]any{
		"server": cfg.server, "context": cfg.contextName,
	}, audit.ResultSuccess, "")
	return st, nil
}

// Clear 删掉粘贴内容，改回读本机文件。
func (s *Service) Clear(ctx context.Context, actor *authsvc.Identity) (*Status, error) {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM k8s_kubeconfig WHERE id = 1`); err != nil {
		return nil, fmt.Errorf("k8smgmt: clear: %w", err)
	}
	s.auditChange(ctx, actor, "k8s_config_clear", "k8s_cluster", "stored", nil, audit.ResultSuccess, "")
	return s.Status(ctx)
}

// Namespaces 列出命名空间。
func (s *Service) Namespaces(ctx context.Context) (*NameList[NamespaceItem], error) {
	var raw nsList
	if err := s.getJSON(ctx, "/api/v1/namespaces", &raw); err != nil {
		return nil, err
	}
	items := make([]NamespaceItem, 0, len(raw.Items))
	for _, it := range raw.Items {
		if it.Metadata.Name == "" {
			continue
		}
		items = append(items, NamespaceItem{Name: it.Metadata.Name, Status: it.Status.Phase})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return &NameList[NamespaceItem]{Items: items}, nil
}

// Deployments 列出一个命名空间里的 Deployment。
func (s *Service) Deployments(ctx context.Context, namespace string) (*NameList[DeploymentItem], error) {
	if err := requireNamespace(namespace); err != nil {
		return nil, err
	}
	var raw depList
	path := "/apis/apps/v1/namespaces/" + url.PathEscape(namespace) + "/deployments"
	if err := s.getJSON(ctx, path, &raw); err != nil {
		return nil, err
	}
	items := make([]DeploymentItem, 0, len(raw.Items))
	for _, it := range raw.Items {
		replicas := 1
		if it.Spec.Replicas != nil {
			replicas = *it.Spec.Replicas
		}
		var images []string
		for _, c := range it.Spec.Template.Spec.Containers {
			if c.Image != "" {
				images = append(images, c.Image)
			}
		}
		items = append(items, DeploymentItem{
			Name: it.Metadata.Name, Namespace: namespace,
			Replicas: replicas, Ready: it.Status.ReadyReplicas,
			Image: strings.Join(images, ", "),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return &NameList[DeploymentItem]{Items: items}, nil
}

// Pods 列出一个命名空间里的 Pod。
func (s *Service) Pods(ctx context.Context, namespace string) (*NameList[PodItem], error) {
	if err := requireNamespace(namespace); err != nil {
		return nil, err
	}
	var raw podList
	path := "/api/v1/namespaces/" + url.PathEscape(namespace) + "/pods"
	if err := s.getJSON(ctx, path, &raw); err != nil {
		return nil, err
	}
	items := make([]PodItem, 0, len(raw.Items))
	for _, it := range raw.Items {
		ready, total, restarts := 0, len(it.Status.ContainerStatuses), 0
		for _, c := range it.Status.ContainerStatuses {
			if c.Ready {
				ready++
			}
			restarts += c.RestartCount
		}
		items = append(items, PodItem{
			Name: it.Metadata.Name, Namespace: namespace, Phase: it.Status.Phase,
			Ready: fmt.Sprintf("%d/%d", ready, total), Node: it.Spec.NodeName, Restarts: restarts,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return &NameList[PodItem]{Items: items}, nil
}

// PodLogs 读取 Pod 日志尾部。
func (s *Service) PodLogs(ctx context.Context, namespace, name string, tail int) (*LogTail, error) {
	if err := requireNamespace(namespace); err != nil {
		return nil, err
	}
	if err := requireName(name); err != nil {
		return nil, err
	}
	if tail < 1 || tail > maxTail {
		return nil, errK8sParam.WithData(map[string]any{"reason": i18n.B("日志行数须在 1 到 2000 之间", "Log lines must be between 1 and 2000")})
	}
	cfg, _, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("/api/v1/namespaces/%s/pods/%s/log?tailLines=%d",
		url.PathEscape(namespace), url.PathEscape(name), tail)
	code, body, err := cfg.call(ctx, http.MethodGet, path, "", nil)
	if err != nil {
		return nil, err
	}
	if code < 200 || code >= 300 {
		return nil, statusErr(code, body)
	}
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if lines == nil {
		lines = []string{}
	}
	return &LogTail{Namespace: namespace, Name: name, Lines: lines}, nil
}

// Scale 调整 Deployment 副本数。
func (s *Service) Scale(ctx context.Context, actor *authsvc.Identity, req ScaleRequest) (*ScaleResult, error) {
	if err := requireNamespace(req.Namespace); err != nil {
		return nil, err
	}
	if err := requireName(req.Name); err != nil {
		return nil, err
	}
	if req.Replicas == nil || *req.Replicas < 0 || *req.Replicas > maxReplicas {
		return nil, errK8sParam.WithData(map[string]any{"reason": i18n.B("副本数须在 0 到 100 之间", "Replicas must be between 0 and 100")})
	}
	payload, err := json.Marshal(map[string]any{"spec": map[string]any{"replicas": *req.Replicas}})
	if err != nil {
		return nil, err
	}
	path := "/apis/apps/v1/namespaces/" + url.PathEscape(req.Namespace) + "/deployments/" + url.PathEscape(req.Name) + "/scale"
	if err := s.patch(ctx, path, "application/merge-patch+json", payload); err != nil {
		s.auditChange(ctx, actor, "k8s_scale", "k8s_deployment", req.Namespace+"/"+req.Name, map[string]any{
			"namespace": req.Namespace, "name": req.Name, "replicas": *req.Replicas,
		}, audit.ResultFailure, symbolOf(err))
		return nil, err
	}
	s.auditChange(ctx, actor, "k8s_scale", "k8s_deployment", req.Namespace+"/"+req.Name, map[string]any{
		"namespace": req.Namespace, "name": req.Name, "replicas": *req.Replicas,
	}, audit.ResultSuccess, "")
	return &ScaleResult{Namespace: req.Namespace, Name: req.Name, Replicas: *req.Replicas}, nil
}

// Restart 给 Pod 模板打上时间注解，触发滚动重启。
func (s *Service) Restart(ctx context.Context, actor *authsvc.Identity, req RestartRequest) (*RestartResult, error) {
	if err := requireNamespace(req.Namespace); err != nil {
		return nil, err
	}
	if err := requireName(req.Name); err != nil {
		return nil, err
	}
	at := time.Now().UTC().Format(time.RFC3339)
	payload, err := json.Marshal(map[string]any{
		"spec": map[string]any{
			"template": map[string]any{
				"metadata": map[string]any{
					"annotations": map[string]any{
						"kubectl.kubernetes.io/restartedAt": at,
					},
				},
			},
		},
	})
	if err != nil {
		return nil, err
	}
	path := "/apis/apps/v1/namespaces/" + url.PathEscape(req.Namespace) + "/deployments/" + url.PathEscape(req.Name)
	if err := s.patch(ctx, path, "application/strategic-merge-patch+json", payload); err != nil {
		s.auditChange(ctx, actor, "k8s_restart", "k8s_deployment", req.Namespace+"/"+req.Name, map[string]any{
			"namespace": req.Namespace, "name": req.Name,
		}, audit.ResultFailure, symbolOf(err))
		return nil, err
	}
	s.auditChange(ctx, actor, "k8s_restart", "k8s_deployment", req.Namespace+"/"+req.Name, map[string]any{
		"namespace": req.Namespace, "name": req.Name, "restartedAt": at,
	}, audit.ResultSuccess, "")
	return &RestartResult{Namespace: req.Namespace, Name: req.Name, RestartedAt: at}, nil
}

// DeletePod 删除一个 Pod。
func (s *Service) DeletePod(ctx context.Context, actor *authsvc.Identity, req DeletePodRequest) (*DeletePodResult, error) {
	if err := requireNamespace(req.Namespace); err != nil {
		return nil, err
	}
	if err := requireName(req.Name); err != nil {
		return nil, err
	}
	cfg, _, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	path := "/api/v1/namespaces/" + url.PathEscape(req.Namespace) + "/pods/" + url.PathEscape(req.Name)
	code, body, callErr := cfg.call(ctx, http.MethodDelete, path, "", nil)
	if callErr != nil {
		s.auditChange(ctx, actor, "k8s_pod_delete", "k8s_pod", req.Namespace+"/"+req.Name, map[string]any{
			"namespace": req.Namespace, "name": req.Name,
		}, audit.ResultFailure, symbolOf(callErr))
		return nil, callErr
	}
	if code < 200 || code >= 300 {
		apiErr := statusErr(code, body)
		s.auditChange(ctx, actor, "k8s_pod_delete", "k8s_pod", req.Namespace+"/"+req.Name, map[string]any{
			"namespace": req.Namespace, "name": req.Name,
		}, audit.ResultFailure, symbolOf(apiErr))
		return nil, apiErr
	}
	s.auditChange(ctx, actor, "k8s_pod_delete", "k8s_pod", req.Namespace+"/"+req.Name, map[string]any{
		"namespace": req.Namespace, "name": req.Name,
	}, audit.ResultSuccess, "")
	return &DeletePodResult{Namespace: req.Namespace, Name: req.Name, Deleted: true}, nil
}

func (s *Service) getJSON(ctx context.Context, path string, dest any) error {
	cfg, _, err := s.load(ctx)
	if err != nil {
		return err
	}
	code, body, err := cfg.call(ctx, http.MethodGet, path, "", nil)
	if err != nil {
		return err
	}
	if code < 200 || code >= 300 {
		return statusErr(code, body)
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return errK8sAPI.WithData(map[string]any{"reason": i18n.B("集群返回的内容无法解析", "Cannot parse the cluster response")})
	}
	return nil
}

func (s *Service) patch(ctx context.Context, path, contentType string, payload []byte) error {
	cfg, _, err := s.load(ctx)
	if err != nil {
		return err
	}
	code, body, err := cfg.call(ctx, http.MethodPatch, path, contentType, payload)
	if err != nil {
		return err
	}
	if code < 200 || code >= 300 {
		return statusErr(code, body)
	}
	return nil
}

func (s *Service) load(ctx context.Context) (resolvedConfig, string, error) {
	cipher, ok, err := s.readCipher(ctx)
	if err != nil {
		return resolvedConfig{}, "", err
	}
	if ok {
		plain, err := s.vault.Decrypt(cipher)
		if err != nil {
			return resolvedConfig{}, "", errK8sBad.WithData(map[string]any{"reason": i18n.B("已保存的 kubeconfig 无法解密", "Cannot decrypt the stored kubeconfig")})
		}
		cfg, err := parseKubeconfig(plain)
		if err != nil {
			return resolvedConfig{}, "", err
		}
		return cfg, "stored", nil
	}
	paths := s.candidates()
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return resolvedConfig{}, "", errK8sBad.WithData(map[string]any{"reason": i18n.B("读取本机 kubeconfig 失败", "Failed to read the local kubeconfig")})
		}
		cfg, err := parseKubeconfig(string(b))
		if err != nil {
			return resolvedConfig{}, "", err
		}
		return cfg, "file", nil
	}
	return resolvedConfig{}, "", errK8sNone
}

func (s *Service) readCipher(ctx context.Context) (string, bool, error) {
	var cipher string
	err := s.db.QueryRowContext(ctx, `SELECT cipher FROM k8s_kubeconfig WHERE id = 1`).Scan(&cipher)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("k8smgmt: read cipher: %w", err)
	}
	return cipher, true, nil
}

func (s *Service) writeCipher(ctx context.Context, cipher string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `UPDATE k8s_kubeconfig SET cipher = ?, updated_at = ? WHERE id = 1`, cipher, now)
	if err != nil {
		return fmt.Errorf("k8smgmt: update cipher: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("k8smgmt: update cipher rows: %w", err)
	}
	if n > 0 {
		return nil
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO k8s_kubeconfig(id, cipher, updated_at) VALUES (1, ?, ?)`, cipher, now); err != nil {
		return fmt.Errorf("k8smgmt: insert cipher: %w", err)
	}
	return nil
}

func requireNamespace(ns string) error {
	if len(ns) == 0 || len(ns) > 63 || !k8sLabelRe.MatchString(ns) {
		return errK8sParam.WithData(map[string]any{"reason": i18n.B("命名空间名称不合法", "Invalid namespace name")})
	}
	return nil
}

func requireName(name string) error {
	if len(name) == 0 || len(name) > 253 || !k8sNameRe.MatchString(name) {
		return errK8sParam.WithData(map[string]any{"reason": i18n.B("资源名称不合法", "Invalid resource name")})
	}
	return nil
}

func (s *Service) auditChange(ctx context.Context, actor *authsvc.Identity, action, objectType, objectID string, detail map[string]any, result, symbol string) {
	if s.audit == nil || actor == nil {
		return
	}
	if detail == nil {
		detail = map[string]any{}
	}
	if symbol != "" {
		detail["error"] = symbol
	}
	_ = s.audit.Record(ctx, audit.Entry{
		ActorName: actor.Username, Category: audit.CategoryChange, Action: action,
		ObjectType: objectType, ObjectID: objectID, Detail: detail,
		Result: result, Source: audit.SourceWeb,
	})
}

func symbolOf(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Symbol()
	}
	return "INTERNAL"
}

type nsList struct {
	Items []struct {
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Status struct {
			Phase string `json:"phase"`
		} `json:"status"`
	} `json:"items"`
}

type depList struct {
	Items []struct {
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec struct {
			Replicas *int `json:"replicas"`
			Template struct {
				Spec struct {
					Containers []struct {
						Image string `json:"image"`
					} `json:"containers"`
				} `json:"spec"`
			} `json:"template"`
		} `json:"spec"`
		Status struct {
			ReadyReplicas int `json:"readyReplicas"`
		} `json:"status"`
	} `json:"items"`
}

type podList struct {
	Items []struct {
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec struct {
			NodeName string `json:"nodeName"`
		} `json:"spec"`
		Status struct {
			Phase             string `json:"phase"`
			ContainerStatuses []struct {
				Ready        bool `json:"ready"`
				RestartCount int  `json:"restartCount"`
			} `json:"containerStatuses"`
		} `json:"status"`
	} `json:"items"`
}
