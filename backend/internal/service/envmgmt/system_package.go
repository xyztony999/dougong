package envmgmt

import (
	"context"
	"errors"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
)

// system_package.go 实现跨模块进程内 OHS `SystemPackageGateway`（B.5：
// api-env-mgmt.md v1.15 增量 §A / api-server-security.md §3.6 B.5）。
//
// 仅复用既有 envpack 通道能力（探测 / 索引刷新 / 可升级查询 / 安装升级 /
// 安装态查询），不改环境台账、不新增 env_type、不新增配置键与外部网络行为。

// SystemChannelInfo 是系统包渠道探测结论（Family ∈ apt|dnf|yum）。
type SystemChannelInfo struct {
	Family    string
	Available bool
	Reason    string
}

// UpgradablePackage 是可升级系统包条目（安全更新判定归消费方 server-security）。
type UpgradablePackage struct {
	Name             string
	CurrentVersion   string
	CandidateVersion string
	Source           string
	Origin           string
	IsSecurity       bool
	Summary          string
}

// SystemPackageResult 是逐包安装/升级结果。
type SystemPackageResult struct {
	Name           string
	CurrentVersion string
	TargetVersion  string
	Result         string // succeeded | failed | skipped
	Error          string
}

// SystemInstallResult 是系统包安装结果（逐包 + 输出尾部）。
type SystemInstallResult struct {
	Packages   []SystemPackageResult
	OutputTail string
}

// SystemPackageGateway 是 B.5 进程内 OHS 提供方实现（main 装配注入消费方；
// 消费方经接口隔离，不反向 import）。
type SystemPackageGateway struct {
	pack *envpack.Gateway
}

// NewSystemPackageGateway 构造系统包通道 OHS 实现。
func NewSystemPackageGateway(pack *envpack.Gateway) *SystemPackageGateway {
	return &SystemPackageGateway{pack: pack}
}

const systemChannelUnavailableReason = "未检测到 apt/dnf/yum 系统包管理器"

// DetectSystemChannel 探测系统包管理器通道可用性（不可用时 Available=false + Reason）。
func (g *SystemPackageGateway) DetectSystemChannel() SystemChannelInfo {
	if g == nil || g.pack == nil {
		return SystemChannelInfo{Available: false, Reason: systemChannelUnavailableReason}
	}
	ch := g.pack.DetectChannel()
	if !ch.Available {
		return SystemChannelInfo{Available: false, Reason: systemChannelUnavailableReason}
	}
	return SystemChannelInfo{Family: ch.Family, Available: true}
}

// RefreshIndex 刷新本机软件源索引（联网仅由消费方管理员显式动作触发，R-09 例外）。
func (g *SystemPackageGateway) RefreshIndex(ctx context.Context) error {
	ch := g.DetectSystemChannel()
	if !ch.Available {
		return errors.New("系统包管理器通道不可用：" + ch.Reason)
	}
	if _, err := g.pack.RefreshIndex(ctx, ch.Family); err != nil {
		return err
	}
	return nil
}

// ListUpgradable 只读本机软件源索引列出可升级系统包（不联网、不刷新索引）。
func (g *SystemPackageGateway) ListUpgradable(ctx context.Context) ([]UpgradablePackage, error) {
	ch := g.DetectSystemChannel()
	if !ch.Available {
		return nil, errors.New("系统包管理器通道不可用：" + ch.Reason)
	}
	items, err := g.pack.ListUpgradable(ctx, ch.Family)
	if err != nil {
		return nil, err
	}
	out := make([]UpgradablePackage, 0, len(items))
	for _, it := range items {
		out = append(out, UpgradablePackage{
			Name: it.Name, CurrentVersion: it.CurrentVersion, CandidateVersion: it.CandidateVersion,
			Source: it.Source, Origin: it.Origin, IsSecurity: it.IsSecurity, Summary: it.Summary,
		})
	}
	return out, nil
}

// InstallSystemPackages 按包名列表逐包安装/升级系统包（apt 非交互 +
// --force-confdef --force-confold；dnf -y；参数数组 R-08；不自动重启系统或服务）。
// 逐包执行并收集结果；任一包失败继续执行其余包以便如实呈现逐包结果。
func (g *SystemPackageGateway) InstallSystemPackages(ctx context.Context, names []string, onOutput func(string)) (SystemInstallResult, error) {
	ch := g.DetectSystemChannel()
	if !ch.Available {
		return SystemInstallResult{}, errors.New("系统包管理器通道不可用：" + ch.Reason)
	}
	if len(names) == 0 {
		return SystemInstallResult{}, errors.New("待安装包清单为空")
	}
	res := SystemInstallResult{Packages: make([]SystemPackageResult, 0, len(names))}
	var tail strings.Builder
	for _, name := range names {
		curVer := ""
		if v, inst, qerr := g.pack.QueryInstalled(ctx, ch.Family, name); qerr == nil && inst {
			curVer = v
		}
		out, err := g.pack.Install(ctx, ch.Family, name)
		if out != "" {
			tail.WriteString(out)
			if !strings.HasSuffix(out, "\n") {
				tail.WriteString("\n")
			}
			if onOutput != nil {
				onOutput(out)
			}
		}
		if err != nil {
			res.Packages = append(res.Packages, SystemPackageResult{
				Name: name, CurrentVersion: curVer, Result: "failed", Error: firstLine(err.Error()),
			})
			continue
		}
		pr := SystemPackageResult{Name: name, CurrentVersion: curVer, Result: "succeeded"}
		if v, inst, qerr := g.pack.QueryInstalled(ctx, ch.Family, name); qerr == nil && inst {
			pr.TargetVersion = v
		}
		res.Packages = append(res.Packages, pr)
	}
	res.OutputTail = tail.String()
	return res, nil
}

// QueryInstalled 查询指定系统包是否已装及版本。
func (g *SystemPackageGateway) QueryInstalled(ctx context.Context, pkgName string) (installed bool, version string, err error) {
	ch := g.DetectSystemChannel()
	if !ch.Available {
		return false, "", errors.New("系统包管理器通道不可用：" + ch.Reason)
	}
	v, inst, qerr := g.pack.QueryInstalled(ctx, ch.Family, pkgName)
	if qerr != nil {
		return false, "", qerr
	}
	return inst, v, nil
}

func firstLine(s string) string {
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return t
		}
	}
	return ""
}
