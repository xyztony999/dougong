package envmgmt

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// 可用版本列表与指定版本（api-env-mgmt.md D-31，v1.9 用户裁决增补）：五通道版本
// 来源——distro 复用环境本体的 ListVersions（只读本机索引不联网）与 dpkg/rpm
// 比较；pip 经 pip index versions（沿 pip 自身源配置，联网）；npm/bun/pnpm 直连
// npm 源包元数据（源=tools.npm_registry，与安装命令同源）。联网查询属 R-09
// 用户主动例外——用户打开版本选择时才查这一个包，清单页不自动逐包检测。

// PackageVersionDTO versions[] 项（relation 相对当前已装版本：newer/same/older；
// 未装或比较不了为 null；prerelease 为 v1.10 additive——semver 带预发布段即
// 测试版，npm 三通道才有该语义，distro/pip 恒 false）。
type PackageVersionDTO struct {
	Version    string  `json:"version"`
	Relation   *string `json:"relation"`
	Prerelease bool    `json:"prerelease"`
}

// PackageVersionsData GET /env/package/versions 响应（versions 新→旧、≤100）。
type PackageVersionsData struct {
	EnvType     string `json:"envType"`
	Manager     string `json:"manager"`
	PackageName string `json:"packageName"`
	// Current 当前已装版本；未装或查询不到为 null（relation 全部 null）。
	Current     *string             `json:"current"`
	Latest      *string             `json:"latest"`
	Versions    []PackageVersionDTO `json:"versions"`
	Note        *string             `json:"note"`
	GeneratedAt string              `json:"generatedAt"`
}

// PackageVersions GET /env/package/versions（PackageVersionLister，D-31）：查看类
// 不写审计；查询失败/超时、包在源里不存在 → ENV_013 data.reason。
func (s *Service) PackageVersions(ctx context.Context, envType, manager, packageName string, phpVersion ...string) (*PackageVersionsData, error) {
	if CatalogByType(envType) == nil {
		return nil, errcodeInvalidEnvType()
	}
	pv, pvErr := s.validatePackagePHPVersionFor(ctx, envType, manager, firstOpt(phpVersion))
	if pvErr != nil {
		return nil, pvErr
	}
	pc, ec := s.resolvePackageContext(ctx, envType, manager, pv)
	if ec != nil {
		return nil, ec
	}
	if !validatePackageName(pc.manager, packageName) {
		return nil, errcodeInvalidPackageName("")
	}
	if pv != "" && pc.manager != storeenv.ManagerPecl && !checkVersionedPackageName(pv, packageName) {
		return nil, errcodeVersionedPackageNameMismatch(pv)
	}
	current := ""
	if v, installed := s.installedPackageVersion(ctx, pc, packageName); installed {
		current = v
	}
	cctx, cancel := context.WithTimeout(ctx, PkgVersionQueryTimeout)
	defer cancel()
	var list []string
	var latest string
	fail := func(zh, en string) (*PackageVersionsData, error) {
		return nil, errcode.ErrEnvPackageVersionListFailed.WithData(map[string]any{
			"envType": envType, "manager": pc.manager, "packageName": packageName,
			"reason": i18n.T(ctx, zh, en)})
	}
	switch pc.manager {
	case storeenv.ManagerDistro:
		vers, err := s.pack.ListVersions(cctx, pc.family, packageName)
		if err != nil {
			return fail("查询仓库可用版本失败："+firstLineOf(err.Error()),
				"Failed to query available versions from the repository: "+firstLineOf(err.Error()))
		}
		list = s.orderDistroVersions(cctx, pc.family, vers)
		if len(list) == 0 {
			return fail("仓库里没有这个包的可用版本，请确认包名",
				"No available versions for this package in the repository; check the package name")
		}
		latest = list[0]
	case storeenv.ManagerPip:
		vers, err := s.pack.PipListVersions(cctx, packageName)
		if err != nil {
			// pip 对「包在源里不存在」与「源不可达」报同一句 No matching distribution
			// found——失败原因只能如实合写（附 pip 的输出尾行）。
			detailZh, detailEn := "pip 命令执行失败", "pip command failed"
			var pe *envpack.PipIndexError
			if errors.As(err, &pe) && pe.Detail != "" {
				detailZh, detailEn = pe.Detail, pe.Detail
			}
			return fail("包在 pip 源里不存在，或源不可达："+detailZh,
				"Package not found in the pip index, or the index is unreachable: "+detailEn)
		}
		list, latest = vers, vers[0]
	case storeenv.ManagerPecl:
		vers, err := s.pack.PeclListVersions(cctx, packageName)
		switch {
		case errors.Is(err, envpack.ErrPackageNotFound):
			return fail("PECL 源里没有这个包，请确认包名",
				"Package not found on PECL; check the package name")
		case err != nil:
			return fail("查询 PECL 源失败："+firstLineOf(err.Error()),
				"Failed to query the PECL source: "+firstLineOf(err.Error()))
		}
		list = vers
		if len(list) == 0 {
			return fail("PECL 源里没有这个包的可用版本",
				"No available versions for this package on PECL")
		}
		latest = list[0]
	default: // npm / bun / pnpm 三通道共用 npm 源包元数据
		reg, err := s.pack.NpmRegistryVersions(cctx, packageName)
		switch {
		case errors.Is(err, envpack.ErrPackageNotFound):
			return fail("npm 源里没有这个包，请确认包名",
				"Package not found in the npm registry; check the package name")
		case err != nil:
			return fail("查询 npm 源失败："+firstLineOf(err.Error()),
				"Failed to query the npm registry: "+firstLineOf(err.Error()))
		}
		list = stableFirst(reverseStrings(reg.Versions))
		if len(list) == 0 {
			return fail("npm 源里没有这个包的可用版本",
				"No available versions for this package in the npm registry")
		}
		latest = reg.Latest
	}
	data := &PackageVersionsData{
		EnvType: envType, Manager: pc.manager, PackageName: packageName,
		Versions:    make([]PackageVersionDTO, 0, len(list)),
		GeneratedAt: formatTS(s.clock()),
	}
	if current != "" {
		data.Current = &current
	}
	if latest != "" {
		data.Latest = &latest
	}
	if note := truncateVersions(ctx, &list); note != "" {
		data.Note = &note
	}
	for _, v := range list {
		data.Versions = append(data.Versions, PackageVersionDTO{
			Version: v, Relation: s.packageVersionRelation(cctx, pc, current, v),
			Prerelease: isNpmPrerelease(v)})
	}
	return data, nil
}

// stableFirst 稳定版在前、测试版在后（各段内保持新→旧）：npm 源的 versions 键是
// 发布序，reverseStrings 后整体新→旧，这里按是否带预发布段分两组稳定拼接
// （v1.10：用户裁决——版本优先看稳定版，测试版单独列）。
func stableFirst(list []string) []string {
	stable := make([]string, 0, len(list))
	pre := make([]string, 0, len(list))
	for _, v := range list {
		if isNpmPrerelease(v) {
			pre = append(pre, v)
		} else {
			stable = append(stable, v)
		}
	}
	return append(stable, pre...)
}

// isNpmPrerelease semver 预发布判定：去掉构建元数据（+…）后主段带 `-` 即为
// 预发布（npm 源的版本键都是合法 semver，不会有其它带连字符的形态）。
func isNpmPrerelease(v string) bool {
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	return strings.IndexByte(v, '-') >= 0
}

// truncateVersions 新→旧截取到 PkgVersionsMax（超出在 note 说明；返回注记，空串=无。
// v1.10 起列表按稳定版优先排序，截断说明同步写明）。
func truncateVersions(ctx context.Context, list *[]string) string {
	if len(*list) <= PkgVersionsMax {
		return ""
	}
	*list = (*list)[:PkgVersionsMax]
	return i18n.T(ctx,
		fmt.Sprintf("可用版本超过 %d 个，仅显示前 %d 个（稳定版优先，测试版在后）", PkgVersionsMax, PkgVersionsMax),
		fmt.Sprintf("More than %d versions are available; showing only the first %d (stable versions first, prereleases after)", PkgVersionsMax, PkgVersionsMax))
}

// orderDistroVersions 仓库版本列表规整为新→旧：apt-cache madison 本身新→旧；
// dnf|yum list --showduplicates 输出旧→新（按输出序反转）。末尾以一次版本比较
// 自检（首项不比末项新则整体翻转）——顺序假设在实机上不成立时也不致倒置。
func (s *Service) orderDistroVersions(ctx context.Context, family string, vers []string) []string {
	if len(vers) < 2 {
		return vers
	}
	out := vers
	if family != "apt" {
		out = reverseStrings(vers)
	}
	if cmp, err := s.pack.CompareVersions(ctx, family, out[0], out[len(out)-1]); err == nil && cmp < 0 {
		out = reverseStrings(out)
	}
	return out
}

// packageVersionRelation 版本相对当前已装版本的新旧关系（编译期结果值
// newer/same/older；未装或比较不了 → nil）：distro 沿 D-23 的 dpkg/rpm 比较、
// npm 系按 semver、pip 按点分数字段简化比较。
func (s *Service) packageVersionRelation(ctx context.Context, pc *packageContext, current, v string) *string {
	if current == "" {
		return nil
	}
	out := ""
	if v == current {
		out = "same"
	} else {
		var cmp int
		var ok bool
		switch pc.manager {
		case storeenv.ManagerDistro:
			cmp, ok = s.compareDistro(ctx, pc.family, v, current)
		case storeenv.ManagerPip:
			cmp, ok = comparePipSimple(v, current)
		default:
			cmp, ok = envpack.CompareSemver(v, current)
		}
		if !ok {
			return nil
		}
		switch {
		case cmp > 0:
			out = "newer"
		case cmp < 0:
			out = "older"
		default:
			out = "same"
		}
	}
	return &out
}

func (s *Service) compareDistro(ctx context.Context, family, v1, v2 string) (int, bool) {
	cmp, err := s.pack.CompareVersions(ctx, family, v1, v2)
	return cmp, err == nil
}

// comparePipSimple pip 版本的点分数字段简化比较（PEP 440 的 epoch/预发布/本地
// 版本等形态比较不了 → ok=false，relation=null 不虚构）。
func comparePipSimple(a, b string) (int, bool) {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		an, aErr := strconv.Atoi(as[i])
		bn, bErr := strconv.Atoi(bs[i])
		if aErr != nil || bErr != nil {
			return 0, false
		}
		if an != bn {
			if an < bn {
				return -1, true
			}
			return 1, true
		}
	}
	switch {
	case len(as) < len(bs):
		return -1, true
	case len(as) > len(bs):
		return 1, true
	}
	return 0, true
}

func reverseStrings(in []string) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[len(in)-1-i] = v
	}
	return out
}
