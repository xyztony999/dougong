package sitemgmt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
)

// migration_ohs.go 实现 migration 跨模块契约登记（api-site-mgmt.md 增量 v3.7）：
// nginx 纳管来源登记 OHS（B.2-3）——登记宝塔 nginx 二进制与配置根（主配置、
// vhost 目录、证书目录）为存量导入扫描来源（Source 标注「宝塔装」）。不改写、
// 不复制、不迁移配置、不修改主配置；存量站点列表/证书识别消费该配置根，加载
// 结论沿用 include 链（未加载如实提示 loaded=false）。
//
// 零 DDL / 零迁移：来源登记落面板数据目录 JSON 侧车文件
// （nginx-adoption-sources.json，0600，原子写），CLI 与服务进程共享。

const nginxAdoptionSourcesFile = "nginx-adoption-sources.json"

// NginxAdoptionSource 是 nginx 纳管来源登记载荷（B.2-3；与迁移侧消费契约同形）。
type NginxAdoptionSource struct {
	BinaryPath string `json:"binaryPath"`
	ConfRoot   string `json:"confRoot"`
	VhostDir   string `json:"vhostDir"`
	CertDir    string `json:"certDir"`
	Source     string `json:"source"`
}

// NginxAdoptionRegistry 是 nginx 纳管来源登记表（按 confRoot 幂等；JSON 侧车
// 持久化，dataDir 为空时退化为进程内内存态）。
type NginxAdoptionRegistry struct {
	dataDir string
	mu      sync.Mutex
	mem     map[string]NginxAdoptionSource // 仅 dataDir 为空时使用
}

// NewNginxAdoptionRegistry 构造登记表（dataDir=面板数据目录）。
func NewNginxAdoptionRegistry(dataDir string) *NginxAdoptionRegistry {
	return &NginxAdoptionRegistry{dataDir: strings.TrimSpace(dataDir), mem: map[string]NginxAdoptionSource{}}
}

func (r *NginxAdoptionRegistry) file() string {
	if r == nil || r.dataDir == "" {
		return ""
	}
	return filepath.Join(r.dataDir, nginxAdoptionSourcesFile)
}

func (r *NginxAdoptionRegistry) loadLocked() (map[string]NginxAdoptionSource, error) {
	out := map[string]NginxAdoptionSource{}
	if r == nil {
		return out, nil
	}
	if r.dataDir == "" {
		for k, v := range r.mem {
			out[k] = v
		}
		return out, nil
	}
	b, err := os.ReadFile(r.file())
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, fmt.Errorf("读取 nginx 纳管来源登记失败: %w", err)
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return out, nil
	}
	var list []NginxAdoptionSource
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("解析 nginx 纳管来源登记失败: %w", err)
	}
	for _, s := range list {
		out[strings.TrimSpace(s.ConfRoot)] = s
	}
	return out, nil
}

func (r *NginxAdoptionRegistry) saveLocked(m map[string]NginxAdoptionSource) error {
	if r == nil {
		return nil
	}
	if r.dataDir == "" {
		r.mem = m
		return nil
	}
	list := make([]NginxAdoptionSource, 0, len(m))
	for _, v := range m {
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ConfRoot < list[j].ConfRoot })
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("编码 nginx 纳管来源登记失败: %w", err)
	}
	if err := os.MkdirAll(r.dataDir, 0o700); err != nil {
		return fmt.Errorf("创建 nginx 纳管来源登记目录失败: %w", err)
	}
	path := r.file()
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("写入 nginx 纳管来源登记失败: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("落盘 nginx 纳管来源登记失败: %w", err)
	}
	return nil
}

// RegisterNginxAdoptionSource 幂等登记 nginx 纳管来源（同 confRoot 更新）。
func (r *NginxAdoptionRegistry) RegisterNginxAdoptionSource(ctx context.Context, src NginxAdoptionSource) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	src.ConfRoot = strings.TrimSpace(src.ConfRoot)
	src.VhostDir = strings.TrimSpace(src.VhostDir)
	if src.ConfRoot == "" && src.VhostDir == "" {
		return errors.New("nginx 纳管来源缺少 confRoot 与 vhostDir")
	}
	key := src.ConfRoot
	if key == "" {
		key = src.VhostDir
	}
	if strings.TrimSpace(src.Source) == "" {
		src.Source = "external_bt"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	m, err := r.loadLocked()
	if err != nil {
		return err
	}
	m[key] = src
	return r.saveLocked(m)
}

// RemoveNginxAdoptionSource 仅撤销本次登记（不删文件、不改配置）。
func (r *NginxAdoptionRegistry) RemoveNginxAdoptionSource(ctx context.Context, confRoot string) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	key := strings.TrimSpace(confRoot)
	r.mu.Lock()
	defer r.mu.Unlock()
	m, err := r.loadLocked()
	if err != nil {
		return err
	}
	if _, ok := m[key]; !ok {
		return nil
	}
	delete(m, key)
	return r.saveLocked(m)
}

// ListNginxAdoptionSources 返回已登记来源（按 confRoot/vhostDir 稳定排序）。
func (r *NginxAdoptionRegistry) ListNginxAdoptionSources(ctx context.Context) ([]NginxAdoptionSource, error) {
	if cerr := ctx.Err(); cerr != nil {
		return nil, cerr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	m, err := r.loadLocked()
	if err != nil {
		return nil, err
	}
	out := make([]NginxAdoptionSource, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ConfRoot != out[j].ConfRoot {
			return out[i].ConfRoot < out[j].ConfRoot
		}
		return out[i].VhostDir < out[j].VhostDir
	})
	return out, nil
}

// ---- Service 门面方法（main 直接注入，CLI 可用独立 registry） ----

// RegisterNginxAdoptionSource 委托内置登记表（B.2-3）。
func (s *Service) RegisterNginxAdoptionSource(ctx context.Context, src NginxAdoptionSource) error {
	return s.adoption.RegisterNginxAdoptionSource(ctx, src)
}

// RemoveNginxAdoptionSource 委托内置登记表（B.2-3）。
func (s *Service) RemoveNginxAdoptionSource(ctx context.Context, confRoot string) error {
	return s.adoption.RemoveNginxAdoptionSource(ctx, confRoot)
}

// ListNginxAdoptionSources 委托内置登记表（只读）。
func (s *Service) ListNginxAdoptionSources(ctx context.Context) ([]NginxAdoptionSource, error) {
	return s.adoption.ListNginxAdoptionSources(ctx)
}

func (s *Service) adoptionSources() []NginxAdoptionSource {
	if s.adoption == nil {
		return nil
	}
	out, err := s.adoption.ListNginxAdoptionSources(context.Background())
	if err != nil {
		slog.WarnContext(context.Background(), "site-mgmt: list nginx adoption sources", "err", err)
		return nil
	}
	return out
}

// scanAdoptionFiles 读取纳管来源 VhostDir（缺省回落 ConfRoot）下的 .conf 文件
// 作为存量导入扫描来源；只读、不改写不复制配置。
func (s *Service) scanAdoptionFiles() []nginxx.FileSnapshot {
	sources := s.adoptionSources()
	if len(sources) == 0 {
		return nil
	}
	var out []nginxx.FileSnapshot
	for _, src := range sources {
		dirs := make([]string, 0, 2)
		if strings.TrimSpace(src.VhostDir) != "" {
			dirs = append(dirs, src.VhostDir)
		} else if strings.TrimSpace(src.ConfRoot) != "" {
			dirs = append(dirs, src.ConfRoot)
		}
		for _, dir := range dirs {
			entries, err := os.ReadDir(dir)
			if err != nil {
				if !os.IsNotExist(err) {
					slog.Warn("site-mgmt: scan adoption dir", "dir", dir, "err", err)
				}
				continue
			}
			names := make([]string, 0, len(entries))
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".conf") {
					continue
				}
				names = append(names, e.Name())
			}
			sort.Strings(names)
			for _, name := range names {
				p := filepath.Join(dir, name)
				b, rerr := os.ReadFile(p)
				if rerr != nil {
					continue
				}
				var mtime time.Time
				if st, serr := os.Stat(p); serr == nil {
					mtime = st.ModTime()
				}
				out = append(out, nginxx.FileSnapshot{
					Path: p, Dir: filepath.Clean(dir), Name: name, Content: string(b), ModTime: mtime,
				})
			}
		}
	}
	return out
}
