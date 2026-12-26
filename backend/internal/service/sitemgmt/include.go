package sitemgmt

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
)

// 配置加载目录识别（v0.7 D-22，S-68-01）：service 侧消费 nginxx.IncludeDetector
// 结论——随 site/list 实时计算不缓存；ManagedWriteDir 为「写入目录选择与加载
// 结论」OHS（db-tools 落地块目录选择 / panel-core 挑战注入候选在第 4 轮消费，
// 签名照 api-site-mgmt.md §4.2.5 契约块）。

// mainConfPath nginx 主配置路径（{conf_root}/nginx.conf 派生，不单设配置键）。
func (s *Service) mainConfPath() string {
	return filepath.Join(s.gw.ConfRoot(), "nginx.conf")
}

// includeReport 一次请求内的 include 链展开结论（纯文件解析、不经 nginx
// 二进制；同一次请求内多次消费同一结论——跨接口复用规则 §4.2.4）。
func (s *Service) includeReport() *nginxx.IncludeReport {
	report, err := nginxx.ResolveIncludes(nginxx.OSConfFS{}, s.mainConfPath(), nginxx.DefaultResolveOptions())
	if err != nil {
		// ResolveIncludes 契约上不返回业务失败（主配置不可读=unknown 结论）；
		// 此分支为防御，按 unknown 保守处理。
		return &nginxx.IncludeReport{Status: CoverageStatusUnknown, MainConf: s.mainConfPath(),
			IncludedFiles: map[string]bool{}, HasTopServer: map[string]bool{}}
	}
	return &report
}

// writeDirCandidates 按既有优先级给出「可放入新站点配置」的目录（acceptsNew
// ∧ exists ∧ writable；D-22/D-03：多可用沿 SCAN_DIR_PRIORITY 取首个）。
func (s *Service) writeDirCandidates(report *nginxx.IncludeReport) []string {
	var out []string
	for _, dir := range s.gw.PriorityDirs() {
		if nginxx.DirAcceptsNew(report, dir) && s.gw.DirWritable(dir) {
			out = append(out, dir)
		}
	}
	return out
}

// ManagedWriteDir 写入目录择定（D-22，OHS 对外）：Status=ok → 候选中按
// SCAN_DIR_PRIORITY 取首个，为空 → SITE_020（ErrNginxNoWritableLoadedDir）；
// Status∈{partial,unknown} → 同式取候选，为空 → 回退 FirstWritableDir（v2.8
// 既有行为）并置 fallback=true。既有优先级目录选择行为不回退（D0 A1 验收）。
func (s *Service) ManagedWriteDir(ctx context.Context) (dir string, fallback bool, err error) {
	report := s.includeReport()
	if cands := s.writeDirCandidates(report); len(cands) > 0 {
		return cands[0], false, nil
	}
	if report.Status == CoverageStatusOK {
		return "", false, s.noWritableLoadedDirErr(report)
	}
	// partial / unknown：回退既有固定优先级（首个存在且可写惯例目录）。
	fb, ferr := s.gw.FirstWritableDir()
	if ferr != nil {
		return "", false, ferr
	}
	return fb, true, nil
}

// noWritableLoadedDirErr SITE_020 载荷（data.mainConf + data.dirs[]）。
func (s *Service) noWritableLoadedDirErr(report *nginxx.IncludeReport) error {
	return errcode.ErrNginxNoWritableLoadedDir.WithData(NoWritableDirData{
		MainConf: report.MainConf,
		Dirs:     s.coverageDirs(report),
	})
}

// coverageDir 单个惯例目录的检测结论项。
type coverageDir struct {
	Dir        string
	Loaded     bool
	AcceptsNew bool
	Exists     bool
	Writable   bool
}

// coverageDirs 按优先级序组装目录级结论（D-22；nginx 二进制不可用亦计算）。
func (s *Service) coverageDirs(report *nginxx.IncludeReport) []CoverageDir {
	out := make([]CoverageDir, 0, len(ScanDirNames))
	for _, dir := range s.gw.PriorityDirs() {
		out = append(out, CoverageDir{
			Dir:        dir,
			Loaded:     nginxx.DirLoaded(report, dir),
			AcceptsNew: nginxx.DirAcceptsNew(report, dir),
			Exists:     s.gw.Exists(dir),
			Writable:   s.gw.DirWritable(dir),
		})
	}
	return out
}

// coverageReason 用户可见的自然语言原因（可直接呈现，不带内部编号——Gate 1
// W-05 订正；status=ok 时 nil）。
func coverageReason(ctx context.Context, report *nginxx.IncludeReport) *string {
	var msg string
	switch report.Status {
	case CoverageStatusUnknown:
		// 「沿用固定优先级」不再写死进原因：无可写目录时该说法失真
		//（回退择定与否由 coverage.writableDir/fallback 如实承载）。
		msg = i18n.T(ctx,
			"无法读取 nginx 主配置（"+report.MainConf+"），不能确认哪些配置目录被加载",
			"Cannot read the nginx main configuration ("+report.MainConf+"); cannot confirm which configuration directories are loaded")
	case CoverageStatusPartial:
		msg = i18n.T(ctx,
			"部分被包含的配置文件无法读取或超出解析上限，检测结论按已解析部分给出",
			"Some included configuration files cannot be read or exceed the parse limit; the detection result is based on the parsed portion")
	default:
		return nil
	}
	v := msg
	return &v
}

// loadedPtr 站点配置文件是否被加载（D-22：unknown 结论时 null——不虚构）。
func loadedPtr(report *nginxx.IncludeReport, file string) *bool {
	if report.Status == CoverageStatusUnknown {
		return nil
	}
	v := nginxx.FileLoaded(report, file)
	return &v
}

// http01CandidatesLoaded v3.0 D-19 修订（Gate 1 W-01）：加载结论 Status=ok
// 时把 HTTP-01 注入候选限定为被 nginx 实际加载的站点配置文件；partial /
// unknown 不限定、沿既有择一规则（IncludedFiles 为空时限定会使全部签发被拒
// 且失败原因失真——与 api-panel-core.md D-P15 同口径）。返回过滤后的候选集
// 与是否处于限定模式。
func (s *Service) http01CandidatesLoaded(report *nginxx.IncludeReport, entries []SiteEntry) ([]SiteEntry, bool) {
	if report.Status != CoverageStatusOK {
		return entries, false
	}
	out := make([]SiteEntry, 0, len(entries))
	for i := range entries {
		if nginxx.FileLoaded(report, entries[i].File) {
			out = append(out, entries[i])
		}
	}
	return out, true
}

// errSiteConfNotLoaded「相关站点配置文件所在目录未被 nginx 加载」的签发前置
// 失败（D-19 v3.0：结论 ok 且目标域名相关块全部未被加载 → 不注入、签发失败，
// data.reason 说明并建议 DNS-01）。
type errSiteConfNotLoaded struct{ file string }

func (e *errSiteConfNotLoaded) texts() (zh, en string) {
	return "相关站点配置文件所在目录未被 nginx 加载（" + e.file + "），无法完成文件验证；请在网站管理页查看提示或改用 DNS-01",
		"The directory containing the relevant site configuration file is not loaded by nginx (" + e.file + "), so file validation cannot be completed; check the prompt on the Sites page or use DNS-01 instead"
}

func (e *errSiteConfNotLoaded) Error() string {
	zh, _ := e.texts()
	return zh
}

// localized 按请求语言返回失败原因（用于错误响应 data.reason）。
func (e *errSiteConfNotLoaded) localized(ctx context.Context) string {
	zh, en := e.texts()
	return i18n.T(ctx, zh, en)
}

// isSiteConfNotLoaded 判定错误是否为加载结论导致的注入前置失败。
func isSiteConfNotLoaded(err error) bool {
	var e *errSiteConfNotLoaded
	return errors.As(err, &e)
}
