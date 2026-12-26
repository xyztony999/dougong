package envmgmt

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
)

// migration_ohs.go 实现 migration 跨模块契约登记（api-env-mgmt.md 增量 v1.14）：
//   - B.2-1 外部环境登记 OHS（ExternalEnvRegistry）：迁移 apply/switch/rollback
//     登记宝塔装外部环境与标准版来源切换；环境实况（EnvList）接入来源维度
//     （external_bt / standard）并纳入观测与服务运维（unitFor/EnvStatus）。
//   - B.2-2 标准版包通道复用：InstallStandardEnv / CandidateVersion /
//     UninstallStandardEnv（复用 envpack 通道；不触发安装后配置就绪引导）。
//
// 零 DDL / 零迁移：外部环境登记落面板数据目录 JSON 侧车文件
// （env-external-registry.json，0600，原子写），进程内 CLI/服务共用同一文件。

const (
	// ExternalEnvSourceBT 是外部（宝塔装）环境来源值。
	ExternalEnvSourceBT = "external_bt"
	// ExternalEnvSourceStandard 是标准版（系统包管理器）环境来源值。
	ExternalEnvSourceStandard = "standard"

	externalEnvRegistryFile = "env-external-registry.json"
)

// ExternalEnv 是外部环境登记载荷（B.2-1；与迁移侧消费契约同形）。
type ExternalEnv struct {
	EnvType     string `json:"envType"`
	Engine      string `json:"engine"`
	BinaryPath  string `json:"binaryPath"`
	ConfigRoot  string `json:"configRoot"`
	DataDir     string `json:"dataDir"`
	ServiceUnit string `json:"serviceUnit"`
	Version     string `json:"version"`
	InitMode    string `json:"initMode"`
	Source      string `json:"source"` // external_bt | standard
	InstallRoot string `json:"installRoot"`
}

// StandardInstallOptions 是标准版安装选项（B.2-2：SkipPostInstallBootstrap
// 恒定不触发安装后配置就绪引导）。
type StandardInstallOptions struct {
	SkipPostInstallBootstrap bool
}

// SetDataDir 设置面板数据目录（外部环境登记侧车文件落位；main/CLI 装配注入）。
func (s *Service) SetDataDir(dir string) { s.dataDir = dir }

func (s *Service) externalEnvFile() string {
	if strings.TrimSpace(s.dataDir) == "" {
		return ""
	}
	return filepath.Join(s.dataDir, externalEnvRegistryFile)
}

// externalEnvKey 是登记幂等键（envType + installRoot，B.2-1 语义）。
func externalEnvKey(envType, installRoot string) string {
	return strings.TrimSpace(envType) + "\x00" + strings.TrimSpace(installRoot)
}

func normalizeExternalEnv(env ExternalEnv) (ExternalEnv, error) {
	env.EnvType = strings.TrimSpace(env.EnvType)
	env.Source = strings.TrimSpace(env.Source)
	env.InstallRoot = strings.TrimSpace(env.InstallRoot)
	if env.EnvType == "" {
		return ExternalEnv{}, errors.New("外部环境登记缺少 envType")
	}
	if CatalogByType(env.EnvType) == nil {
		return ExternalEnv{}, fmt.Errorf("外部环境登记 envType 非法: %s", env.EnvType)
	}
	switch env.Source {
	case "":
		env.Source = ExternalEnvSourceBT
	case ExternalEnvSourceBT, ExternalEnvSourceStandard:
	default:
		return ExternalEnv{}, fmt.Errorf("外部环境登记 source 非法: %s", env.Source)
	}
	return env, nil
}

func (s *Service) loadExternalEnvs() (map[string]ExternalEnv, error) {
	out := map[string]ExternalEnv{}
	path := s.externalEnvFile()
	if path == "" {
		return out, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, fmt.Errorf("读取外部环境登记失败: %w", err)
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return out, nil
	}
	var list []ExternalEnv
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("解析外部环境登记失败: %w", err)
	}
	for _, e := range list {
		out[externalEnvKey(e.EnvType, e.InstallRoot)] = e
	}
	return out, nil
}

func (s *Service) saveExternalEnvsLocked(m map[string]ExternalEnv) error {
	path := s.externalEnvFile()
	if path == "" {
		return nil
	}
	list := make([]ExternalEnv, 0, len(m))
	for _, e := range m {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].EnvType != list[j].EnvType {
			return list[i].EnvType < list[j].EnvType
		}
		return list[i].InstallRoot < list[j].InstallRoot
	})
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("创建外部环境登记目录失败: %w", err)
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("编码外部环境登记失败: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("写入外部环境登记失败: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("落盘外部环境登记失败: %w", err)
	}
	return nil
}

// RegisterExternalEnv 幂等登记外部环境（同 envType + installRoot 按后写更新；
// 不重装、不替换、不强制启停，B.2-1）。
func (s *Service) RegisterExternalEnv(ctx context.Context, env ExternalEnv) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	env, err := normalizeExternalEnv(env)
	if err != nil {
		return err
	}
	s.extMu.Lock()
	defer s.extMu.Unlock()
	m, err := s.loadExternalEnvs()
	if err != nil {
		return err
	}
	m[externalEnvKey(env.EnvType, env.InstallRoot)] = env
	return s.saveExternalEnvsLocked(m)
}

// RemoveExternalEnvRegistration 仅撤销本次迁移登记（不删除文件/服务，B.2-1）。
func (s *Service) RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error {
	if cerr := ctx.Err(); cerr != nil {
		return cerr
	}
	s.extMu.Lock()
	defer s.extMu.Unlock()
	m, err := s.loadExternalEnvs()
	if err != nil {
		return err
	}
	key := externalEnvKey(envType, installRoot)
	if _, ok := m[key]; !ok {
		return nil
	}
	delete(m, key)
	return s.saveExternalEnvsLocked(m)
}

// ListExternalEnvs 返回已登记外部环境清单（按 envType/installRoot 稳定排序）。
func (s *Service) ListExternalEnvs(ctx context.Context) ([]ExternalEnv, error) {
	if cerr := ctx.Err(); cerr != nil {
		return nil, cerr
	}
	s.extMu.Lock()
	defer s.extMu.Unlock()
	m, err := s.loadExternalEnvs()
	if err != nil {
		return nil, err
	}
	out := make([]ExternalEnv, 0, len(m))
	for _, e := range m {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].EnvType != out[j].EnvType {
			return out[i].EnvType < out[j].EnvType
		}
		return out[i].InstallRoot < out[j].InstallRoot
	})
	return out, nil
}

// externalEnvFor 返回指定环境类型的首条外部登记（按 installRoot 排序）。
func (s *Service) externalEnvFor(ctx context.Context, envType string) (ExternalEnv, bool) {
	envs, err := s.ListExternalEnvs(ctx)
	if err != nil {
		slog.WarnContext(ctx, "envmgmt: load external env registry", "err", err)
		return ExternalEnv{}, false
	}
	for _, e := range envs {
		if e.EnvType == envType {
			return e, true
		}
	}
	return ExternalEnv{}, false
}

// externalUnitFor 返回外部登记的服务单元（无登记/无单元返回空）。
func (s *Service) externalUnitFor(ctx context.Context, envType string) string {
	if env, ok := s.externalEnvFor(ctx, envType); ok {
		return strings.TrimSpace(env.ServiceUnit)
	}
	return ""
}

// ---- B.2-2 标准版包通道复用（不触发安装后配置就绪引导） ----

func distroPkgFor(entry *CatalogEntry, family string) string {
	if entry == nil {
		return ""
	}
	cands := entry.PkgByFamily[family]
	if len(cands) == 0 {
		return ""
	}
	return cands[0]
}

// CandidateVersion 读取仓库候选标准版版本（只读本机索引；首个非空版本）。
func (s *Service) CandidateVersion(ctx context.Context, envType string) (string, error) {
	entry := CatalogByType(envType)
	if entry == nil {
		return "", fmt.Errorf("标准版包通道不支持该服务类型: %s", envType)
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return "", errors.New("包管理器通道不可用（未检出 apt/dnf/yum）")
	}
	pkg := distroPkgFor(entry, ch.Family)
	if pkg == "" {
		return "", fmt.Errorf("服务类型不在标准版包映射内: %s", envType)
	}
	versions, err := s.pack.ListVersions(ctx, ch.Family, pkg)
	if err != nil {
		return "", fmt.Errorf("查询标准版候选版本失败: %w", err)
	}
	for _, v := range versions {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v), nil
		}
	}
	return "", nil
}

// InstallStandardEnv 经既有包管理器通道安装发行版标准版包（B.2-2；不执行
// 安装后配置就绪引导，配置与凭据登记由迁移切换流程接管）。
func (s *Service) InstallStandardEnv(ctx context.Context, envType string, opts StandardInstallOptions) error {
	_ = opts // 该入口恒不触发 bootstrap；保留选项以匹配消费契约
	entry := CatalogByType(envType)
	if entry == nil {
		return fmt.Errorf("标准版包通道不支持该服务类型: %s", envType)
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return errors.New("包管理器通道不可用（未检出 apt/dnf/yum）")
	}
	pkg := distroPkgFor(entry, ch.Family)
	if pkg == "" {
		return fmt.Errorf("服务类型不在标准版包映射内: %s", envType)
	}
	if _, rerr := s.pack.RefreshIndex(ctx, ch.Family); rerr != nil {
		slog.WarnContext(ctx, "envmgmt: refresh index before standard install failed (continue)", "family", ch.Family, "err", rerr)
	}
	if _, err := s.pack.Install(ctx, ch.Family, pkg); err != nil {
		return fmt.Errorf("安装标准版包 %s 失败: %w", pkg, err)
	}
	return nil
}

// UninstallStandardEnv 卸载标准版包（切换回滚且确认卸载时；不删除业务数据）。
func (s *Service) UninstallStandardEnv(ctx context.Context, envType string) error {
	entry := CatalogByType(envType)
	if entry == nil {
		return fmt.Errorf("标准版包通道不支持该服务类型: %s", envType)
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return errors.New("包管理器通道不可用（未检出 apt/dnf/yum）")
	}
	cands := entry.PkgByFamily[ch.Family]
	if len(cands) == 0 {
		return fmt.Errorf("服务类型不在标准版包映射内: %s", envType)
	}
	var removed bool
	for _, pkg := range cands {
		_, installed, err := s.pack.QueryInstalled(ctx, ch.Family, pkg)
		if err != nil {
			return fmt.Errorf("检查标准版包 %s 安装状态失败: %w", pkg, err)
		}
		if !installed {
			continue
		}
		if _, err := s.pack.Remove(ctx, ch.Family, pkg); err != nil {
			return fmt.Errorf("卸载标准版包 %s 失败: %w", pkg, err)
		}
		removed = true
	}
	if !removed {
		return nil // 幂等：已卸载/未安装视为成功
	}
	return nil
}

// 编译期断言：Service 实现迁移侧消费契约（B.2-1/B.2-2）。
var (
	_ interface {
		RegisterExternalEnv(ctx context.Context, env ExternalEnv) error
		RemoveExternalEnvRegistration(ctx context.Context, envType, installRoot string) error
		ListExternalEnvs(ctx context.Context) ([]ExternalEnv, error)
	} = (*Service)(nil)
	_ interface {
		InstallStandardEnv(ctx context.Context, envType string, opts StandardInstallOptions) error
		CandidateVersion(ctx context.Context, envType string) (string, error)
		UninstallStandardEnv(ctx context.Context, envType string) error
	} = (*Service)(nil)
)
