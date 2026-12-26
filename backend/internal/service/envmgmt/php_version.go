package envmgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// v1.11 PHP 多版本并存供给（api-env-mgmt.md v1.11，D-33~D-36）：版本清单
// 零台账投影、并存安装/升级（sury 源代配）、卸载三重守卫（发起时 + worker
// 执行前二次复查）；既有接口以可选 phpVersion 参数按版本寻址。

// 业务常量（api-env-mgmt.md §3.4 v1.11）。
const (
	// PHPVersionTracks 面板供给的 PHP 版本轨道（D-33；EOL 版本不提供）。
	PHPVersionTracks = "8.1,8.2,8.3,8.4"
	// PHPFPMUnitTemplate 版本化服务单元模板（{X.Y} 已过 PHP_VERSION_PATTERN）。
	PHPFPMUnitTemplate = "php{X.Y}-fpm.service"
	// PHPFPMConfigDir 版本化配置目录模板。
	PHPFPMConfigDir = "/etc/php/{X.Y}/fpm"
	// SuryListPath / SuryKeyringPath / SuryRepoURL / SuryKeyURL sury 源常量
	// （与 adapter/envpack 同值；单一事实源在适配层，此处 re-export）。
	SuryListPath    = envpack.SuryListPath
	SuryKeyringPath = envpack.SuryKeyringPath
	SuryRepoURL     = envpack.SuryRepoURL
	SuryKeyURL      = envpack.SuryKeyURL
)

// phpVersionTracks PHP 版本轨道清单（轨道序）。
var phpVersionTracks = []string{"8.1", "8.2", "8.3", "8.4"}

// phpVersionPattern PHP 版本串白名单（D-36；进入 apt 参数前收窄，R-08）。
var phpVersionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)

// phpDistroMatrix 发行版自带 PHP 版本矩阵（D-33；设计取值，实现期联网核对）。
// key = ID + "/" + VERSION_CODENAME（或 VERSION_ID 主代际回退）。
var phpDistroMatrix = map[string]string{
	"debian/bookworm": "8.2",
	"debian/trixie":   "8.4",
	"debian/12":       "8.2",
	"debian/13":       "8.4",
	"ubuntu/jammy":    "8.1",
	"ubuntu/noble":    "8.3",
	"ubuntu/22.04":    "8.1",
	"ubuntu/24.04":    "8.3",
}

// PhpVersionFacts 环境实况读契约（PhpVersionSource，env-mgmt 提供、site-mgmt
// 消费；Versions 升序，Default=已装最高版本仅面板预选值）。
type PhpVersionFacts struct {
	Versions              []string
	Default               string
	MultiVersionSupported bool
}

// PhpVersionUsageGateway PHP 版本卸载在用守卫读契约（site-mgmt 提供，main 装配
// 注入；err 非 nil=读取失败，调用方保守按在用拒绝）。
type PhpVersionUsageGateway interface {
	VersionInUse(ctx context.Context, phpVersion string) (inUse bool, sites []string, err error)
}

// SetPhpVersionUsage 注入 PHP 版本在用判定读契约（main 装配期调用）。
func (s *Service) SetPhpVersionUsage(gw PhpVersionUsageGateway) { s.phpUsage = gw }

// ---- DTO ----

// PhpVersionItem 版本清单条目（GET /env/php/versions）。
type PhpVersionItem struct {
	Version        string  `json:"version"`
	Installed      *bool   `json:"installed"`
	InTrack        bool    `json:"inTrack"`
	Installable    bool    `json:"installable"`
	InstallBlock   *string `json:"installBlock"`
	ServiceRunning *bool   `json:"serviceRunning"`
	ServiceEnabled *bool   `json:"serviceEnabled"`
	IsDefault      bool    `json:"isDefault"`
	InUseBySites   *bool   `json:"inUseBySites"`
	RunningTaskID  *int64  `json:"runningTaskId"`
}

// PhpVersionsData GET /env/php/versions 响应。
type PhpVersionsData struct {
	Supported       bool             `json:"supported"`
	SupportedReason *string          `json:"supportedReason"`
	Channel         ChannelDTO       `json:"channel"`
	DefaultVersion  *string          `json:"defaultVersion"`
	Tracks          []string         `json:"tracks"`
	Versions        []PhpVersionItem `json:"versions"`
	GeneratedAt     string           `json:"generatedAt"`
}

// PhpTaskCreatedData POST /env/php/install·uninstall 响应。
type PhpTaskCreatedData struct {
	TaskID     int64  `json:"taskId"`
	PHPVersion string `json:"phpVersion"`
	Action     string `json:"action"`
}

// PHPVersionProfileItem profile 响应 phpVersions[] 项。
type PHPVersionProfileItem struct {
	Version   string `json:"version"`
	Installed bool   `json:"installed"`
	Default   bool   `json:"default"`
}

// ---- 平台与版本辅助 ----

type phpPlatformInfo struct {
	Channel         envpack.Channel
	ID              string
	Codename        string
	VersionID       string
	DistroVersion   string
	Supported       bool
	SupportedReason string
}

// phpPlatform 判定 PHP 多版本支持（Debian/Ubuntu + apt → supported）。
func (s *Service) phpPlatform(ctx context.Context) phpPlatformInfo {
	ch := s.pack.DetectChannel()
	info := phpPlatformInfo{Channel: ch}
	if !ch.Available {
		info.SupportedReason = "channel_unavailable"
		return info
	}
	id, codename, versionID, err := s.pack.OSReleaseInfo(ctx)
	if err != nil {
		info.SupportedReason = "unsupported_distro"
		return info
	}
	info.ID, info.Codename, info.VersionID = id, codename, versionID
	info.DistroVersion = phpDistroVersion(id, codename, versionID)
	if ch.Family != "apt" || (id != "debian" && id != "ubuntu") {
		info.SupportedReason = "unsupported_distro"
		return info
	}
	// D-33 ②：矩阵外发行版按环境级 php-fpm 元包已装实况的主次版本兜底。
	if info.DistroVersion == "" {
		if pv, inst, qerr := s.pack.QueryInstalled(ctx, ch.Family, "php-fpm"); qerr == nil && inst {
			if m := phpPkgVersionRe.FindStringSubmatch(strings.TrimSpace(pv)); m != nil {
				info.DistroVersion = m[1]
			}
		}
	}
	info.Supported = true
	return info
}

var phpPkgVersionRe = regexp.MustCompile(`([0-9]+\.[0-9]+)`)

// phpDistroVersion 发行版自带 PHP 版本（矩阵命中；未命中返回空串）。
func phpDistroVersion(id, codename, versionID string) string {
	if codename != "" {
		if v, ok := phpDistroMatrix[id+"/"+codename]; ok {
			return v
		}
	}
	if versionID != "" {
		if v, ok := phpDistroMatrix[id+"/"+versionID]; ok {
			return v
		}
		major := versionID
		if i := strings.IndexByte(major, '.'); i >= 0 {
			major = major[:i]
		}
		if v, ok := phpDistroMatrix[id+"/"+major]; ok {
			return v
		}
	}
	return ""
}

func phpFPMUnit(version string) string {
	return "php" + version + "-fpm.service"
}

// phpVersionInTracks 是否在面板版本轨道内。
func phpVersionInTracks(v string) bool {
	for _, t := range phpVersionTracks {
		if t == v {
			return true
		}
	}
	return false
}

func comparePHPVersionStrings(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		av, bv := 0, 0
		if i < len(as) {
			av, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			bv, _ = strconv.Atoi(bs[i])
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return strings.Compare(a, b)
}

// installedPHPFacts 已装 PHP-FPM 版本实况（探测失败 ok=false，不虚构）。
func (s *Service) installedPHPFacts(ctx context.Context) (facts []envpack.PHPVersionFact, family string, ok bool) {
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, "", false
	}
	facts, err := s.pack.ListPhpVersions(ctx, ch.Family)
	if err != nil {
		return nil, ch.Family, false
	}
	sort.Slice(facts, func(i, j int) bool {
		return comparePHPVersionStrings(facts[i].Version, facts[j].Version) < 0
	})
	return facts, ch.Family, true
}

func phpFactsVersions(facts []envpack.PHPVersionFact) []string {
	out := make([]string, 0, len(facts))
	for _, f := range facts {
		out = append(out, f.Version)
	}
	return out
}

func phpHighestVersion(facts []envpack.PHPVersionFact) string {
	if len(facts) == 0 {
		return ""
	}
	best := facts[0].Version
	for _, f := range facts[1:] {
		if comparePHPVersionStrings(f.Version, best) > 0 {
			best = f.Version
		}
	}
	return best
}

// InstalledPhpVersions 环境实况读契约（PhpVersionSource，site-mgmt 消费）：
// 已装版本升序 / 默认版本（已装最高）/ 是否支持并存；通道不可用或探测失败
// 返回 error（调用方映射 SITE_025 version_source_unavailable）。
func (s *Service) InstalledPhpVersions(ctx context.Context) (PhpVersionFacts, error) {
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return PhpVersionFacts{}, errors.New(i18n.T(ctx, "包管理器通道不可用", "Package manager channel is unavailable"))
	}
	facts, err := s.pack.ListPhpVersions(ctx, ch.Family)
	if err != nil {
		return PhpVersionFacts{}, err
	}
	sort.Slice(facts, func(i, j int) bool {
		return comparePHPVersionStrings(facts[i].Version, facts[j].Version) < 0
	})
	multi := false
	if id, codename, versionID, oerr := s.pack.OSReleaseInfo(ctx); oerr == nil && ch.Family == "apt" {
		multi = id == "debian" || id == "ubuntu"
		_ = codename
		_ = versionID
	}
	return PhpVersionFacts{
		Versions: phpFactsVersions(facts), Default: phpHighestVersion(facts),
		MultiVersionSupported: multi,
	}, nil
}

// ---- GET /env/php/versions ----

// PhpVersions GET /env/php/versions（两角色；查看类不写审计）：轨道 ∪ 发行版
// 自带 ∪ 实况检出；逐版本已装 / 服务态 / 默认 / 在用 / 在途标记。
func (s *Service) PhpVersions(ctx context.Context) (*PhpVersionsData, error) {
	plat := s.phpPlatform(ctx)
	data := &PhpVersionsData{
		Supported:   plat.Supported,
		Channel:     ChannelDTO{Family: plat.Channel.Family, Available: plat.Channel.Available},
		Tracks:      append([]string(nil), phpVersionTracks...),
		Versions:    []PhpVersionItem{},
		GeneratedAt: formatTS(s.clock()),
	}
	if !plat.Supported {
		reason := plat.SupportedReason
		data.SupportedReason = &reason
	}
	var facts []envpack.PHPVersionFact
	probeOK := false
	if plat.Channel.Available {
		f, err := s.pack.ListPhpVersions(ctx, plat.Channel.Family)
		if err == nil {
			probeOK = true
			facts = f
			sort.Slice(facts, func(i, j int) bool {
				return comparePHPVersionStrings(facts[i].Version, facts[j].Version) < 0
			})
		}
	}
	installedSet := map[string]bool{}
	for _, f := range facts {
		installedSet[f.Version] = true
	}
	defaultVersion := phpHighestVersion(facts)
	if defaultVersion != "" {
		v := defaultVersion
		data.DefaultVersion = &v
	}
	// 版本清单：轨道序 ∪ 发行版自带（轨道去重）∪ 已装轨道外（追加末尾）。
	order := make([]string, 0, len(phpVersionTracks)+len(facts))
	seen := map[string]bool{}
	add := func(v string) {
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		order = append(order, v)
	}
	for _, t := range phpVersionTracks {
		add(t)
	}
	if plat.DistroVersion != "" {
		add(plat.DistroVersion)
	}
	for _, f := range facts {
		add(f.Version) // 轨道外已装版本追加末尾（inTrack=false）
	}
	var runningTaskID *int64
	if s.store != nil {
		if t, err := s.store.Task().InFlight(ctx, storeenv.EnvPHPFPM); err == nil && t != nil {
			id := t.ID
			runningTaskID = &id
		}
	}
	for _, ver := range order {
		inTrack := phpVersionInTracks(ver)
		item := PhpVersionItem{Version: ver, InTrack: inTrack, RunningTaskID: runningTaskID}
		var installed bool
		if probeOK {
			installed = installedSet[ver]
			v := installed
			item.Installed = &v
		}
		item.IsDefault = installed && ver == defaultVersion
		if probeOK {
			item.Installable = plat.Supported && inTrack && !installed
		}
		switch {
		case installed:
			block := "installed"
			item.InstallBlock = &block
		case !inTrack && probeOK:
			block := "out_of_track"
			item.InstallBlock = &block
		case !plat.Supported:
			block := "unsupported_distro"
			if plat.SupportedReason == "unsupported_distro" || plat.SupportedReason == "channel_unavailable" {
				block = "unsupported_distro"
			}
			item.InstallBlock = &block
		case probeOK && !inTrack:
			block := "unsupported_version"
			item.InstallBlock = &block
		}
		if installed {
			if d, derr := s.sysd.GetUnit(ctx, phpFPMUnit(ver)); derr == nil {
				r, e := unitServiceStates(d)
				if r != nil {
					item.ServiceRunning, item.ServiceEnabled = r, e
				}
			}
			if s.phpUsage != nil {
				inUse, _, uerr := s.phpUsage.VersionInUse(ctx, ver)
				if uerr == nil {
					v := inUse
					item.InUseBySites = &v
				}
			}
		}
		data.Versions = append(data.Versions, item)
	}
	return data, nil
}

// ---- POST /env/php/install ----

// PhpInstall POST /env/php/install（admin+CSRF）：并存安装 / 升级指定版本。
func (s *Service) PhpInstall(ctx context.Context, actor *authsvc.Identity, phpVersion string) (*PhpTaskCreatedData, error) {
	phpVersion = strings.TrimSpace(phpVersion)
	if !phpVersionPattern.MatchString(phpVersion) {
		return nil, phpVersionInvalidField(ctx)
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, errcodeChannelUnavailable(ctx, "包管理器不可用（未检出 apt/dnf/yum）")
	}
	plat := s.phpPlatform(ctx)
	if !plat.Supported {
		return nil, errcode.ErrEnvPHPVersionUnsupported.WithData(map[string]any{
			"phpVersion": phpVersion, "reason": "unsupported_distro"})
	}
	facts, _, probeOK := s.installedPHPFacts(ctx)
	installed := false
	for _, f := range facts {
		if f.Version == phpVersion {
			installed = true
			break
		}
	}
	if !phpVersionInTracks(phpVersion) {
		reason := "unsupported_version"
		if probeOK && installed {
			reason = "out_of_track"
		}
		return nil, errcode.ErrEnvPHPVersionUnsupported.WithData(map[string]any{
			"phpVersion": phpVersion, "reason": reason})
	}
	action := storeenv.ActionInstall
	if installed {
		action = storeenv.ActionUpgrade
	}
	auditAction := AuditActionEnvPHPVersionInstallStarted
	detail := map[string]any{"envType": storeenv.EnvPHPFPM, "phpVersion": phpVersion, "action": action}
	taskID, err := s.createPHPVersionTask(ctx, actor, action, phpVersion, auditAction, detail)
	if err != nil {
		return nil, err
	}
	s.dispatchWorker(taskID)
	return &PhpTaskCreatedData{TaskID: taskID, PHPVersion: phpVersion, Action: action}, nil
}

// ---- POST /env/php/uninstall ----

// PhpUninstall POST /env/php/uninstall（admin+CSRF）：卸载指定版本；三重守卫
// 硬阻断（在用 / 读取失败 / 最后版本）+ worker 执行前二次复查（D-35）。
func (s *Service) PhpUninstall(ctx context.Context, actor *authsvc.Identity, phpVersion string) (*PhpTaskCreatedData, error) {
	phpVersion = strings.TrimSpace(phpVersion)
	if !phpVersionPattern.MatchString(phpVersion) {
		return nil, phpVersionInvalidField(ctx)
	}
	ch := s.pack.DetectChannel()
	if !ch.Available {
		return nil, errcodeChannelUnavailable(ctx, "包管理器不可用（未检出 apt/dnf/yum）")
	}
	facts, _, probeOK := s.installedPHPFacts(ctx)
	installed := false
	if probeOK {
		for _, f := range facts {
			if f.Version == phpVersion {
				installed = true
				break
			}
		}
	}
	if !installed {
		return nil, errcode.ErrEnvNotInstalled.WithData(map[string]any{
			"installed": false, "phpVersion": phpVersion})
	}
	// I-01 互斥预检（创建事务内再次判定；先于守卫拒绝，避免在途时泄漏守卫信息）。
	if ec := s.phpTaskInFlightPrecheck(ctx); ec != nil {
		return nil, ec
	}
	if ec := s.phpUninstallGuard(ctx, phpVersion, facts); ec != nil {
		return nil, ec
	}
	auditAction := AuditActionEnvPHPVersionUninstallStarted
	detail := map[string]any{"envType": storeenv.EnvPHPFPM, "phpVersion": phpVersion}
	taskID, err := s.createPHPVersionTask(ctx, actor, storeenv.ActionUninstall, phpVersion, auditAction, detail)
	if err != nil {
		return nil, err
	}
	s.dispatchWorker(taskID)
	return &PhpTaskCreatedData{TaskID: taskID, PHPVersion: phpVersion, Action: storeenv.ActionUninstall}, nil
}

func phpVersionInvalidField(ctx context.Context) *errcode.Error {
	return errcode.ErrValidation.WithFields(errcode.Field(
		"phpVersion", "PHP 版本格式不合法（形如 8.2）", "Invalid PHP version format (for example 8.2)"))
}

// phpTaskInFlightPrecheck 版本任务互斥预检（ENV_003；与 createTask 同口径）。
func (s *Service) phpTaskInFlightPrecheck(ctx context.Context) *errcode.Error {
	if s.store == nil {
		return nil
	}
	if t, err := s.store.Task().InFlight(ctx, storeenv.EnvPHPFPM); err == nil && t != nil {
		return errcodeTaskInFlightScoped(t.ID, "env")
	}
	if t, err := s.store.PackageTask().InFlightByEnv(ctx, storeenv.EnvPHPFPM); err == nil && t != nil {
		return errcodeTaskInFlightScoped(t.ID, "package")
	}
	return nil
}

// phpUninstallGuard 卸载三重守卫（D-35 ②）：在用 / 读取失败 / 最后版本。
// 返回 nil 表示通过。
func (s *Service) phpUninstallGuard(ctx context.Context, phpVersion string, facts []envpack.PHPVersionFact) *errcode.Error {
	// a. 在用守卫（PhpVersionUsageGateway；读取失败保守拒绝）。
	if s.phpUsage == nil {
		return errcode.ErrEnvPHPVersionInUse.WithData(map[string]any{
			"phpVersion": phpVersion, "reason": "usage_unknown"})
	}
	inUse, sites, uerr := s.phpUsage.VersionInUse(ctx, phpVersion)
	if uerr != nil {
		return errcode.ErrEnvPHPVersionInUse.WithData(map[string]any{
			"phpVersion": phpVersion, "reason": "usage_unknown"})
	}
	if inUse {
		if sites == nil {
			sites = []string{}
		}
		return errcode.ErrEnvPHPVersionInUse.WithData(map[string]any{
			"phpVersion": phpVersion, "reason": "in_use", "sites": sites})
	}
	// b. 最后版本守卫：已装版本数 ≤ 1。
	if len(facts) <= 1 {
		return errcode.ErrEnvPHPVersionInUse.WithData(map[string]any{
			"phpVersion": phpVersion, "reason": "last_installed"})
	}
	return nil
}

// createPHPVersionTask 版本任务创建 + 发起审计同事务（I-01/I-03/I-17）。
func (s *Service) createPHPVersionTask(ctx context.Context, actor *authsvc.Identity,
	action, phpVersion, auditAction string, detail map[string]any) (int64, error) {
	if s.store == nil {
		return 0, fmt.Errorf("envmgmt: store unavailable")
	}
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("envmgmt: create task tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if inflight, ierr := tx.Task().InFlight(ctx, storeenv.EnvPHPFPM); ierr != nil {
		return 0, fmt.Errorf("envmgmt: in-flight check: %w", ierr)
	} else if inflight != nil {
		return 0, errcodeTaskInFlightScoped(inflight.ID, "env")
	}
	if inflight, ierr := tx.PackageTask().InFlightByEnv(ctx, storeenv.EnvPHPFPM); ierr != nil {
		return 0, fmt.Errorf("envmgmt: package in-flight check: %w", ierr)
	} else if inflight != nil {
		return 0, errcodeTaskInFlightScoped(inflight.ID, "package")
	}
	pv := phpVersion
	id, cerr := tx.Task().Create(ctx, storeenv.Task{
		EnvType: storeenv.EnvPHPFPM, Action: action, RequestedBy: actorName(actor),
		TargetVersion: &pv,
	})
	if cerr != nil {
		return 0, fmt.Errorf("envmgmt: php task create: %w", cerr)
	}
	auditDetail := make(map[string]any, len(detail)+1)
	for k, v := range detail {
		auditDetail[k] = v
	}
	auditDetail["taskId"] = id
	if aerr := tx.Audit().Append(ctx,
		auditEntry(actor, auditAction, ObjectTypeEnvTask, fmtAppendID(id), auditDetail),
		s.clock()); aerr != nil {
		return 0, fmt.Errorf("envmgmt: php task create audit: %w", aerr)
	}
	if cerr := tx.Commit(); cerr != nil {
		return 0, fmt.Errorf("envmgmt: php task create commit: %w", cerr)
	}
	return id, nil
}

// runPhpVersionTask worker 版本级执行链（D-34/D-35）：安装/升级 = [sury
// 代配] → RefreshIndex → Install(php{X.Y}-fpm)；卸载 = 执行前二次复查 →
// ListPhpVersionPackages → Remove 逐包显式移除（不 autoremove）。
func (s *Service) runPhpVersionTask(ctx context.Context, task storeenv.Task, ch envpack.Channel,
	ring *outputRing, finish func(status string, taskErr *string, out string, bootstrapStatus, bootstrapNote *string)) {
	if task.TargetVersion == nil || !phpVersionPattern.MatchString(*task.TargetVersion) {
		e := "任务缺少合法的目标版本"
		finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
		return
	}
	phpVer := *task.TargetVersion
	family := ch.Family
	ring.append(fmt.Sprintf("[php] %s %s", task.Action, phpVer))
	if task.Action == storeenv.ActionUninstall {
		// 执行前二次复查（在用 + 最后版本；不通过零变更）。
		facts, _, ok := s.installedPHPFacts(ctx)
		if !ok {
			ring.append("[guard] usage_unknown")
			e := "执行前复查未通过：无法读取已装 PHP 版本清单"
			finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
			return
		}
		stillInstalled := false
		for _, f := range facts {
			if f.Version == phpVer {
				stillInstalled = true
				break
			}
		}
		if !stillInstalled {
			e := "执行前复查未通过：目标版本已不在已装清单中"
			finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
			return
		}
		if ec := s.phpUninstallGuard(ctx, phpVer, facts); ec != nil {
			reason := ecReasonCode(ec)
			ring.append("[guard] " + reason)
			e := "执行前复查未通过：" + reason
			finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
			return
		}
		pkgs, err := s.pack.ListPhpVersionPackages(ctx, family, phpVer)
		if err != nil {
			e := "查询该版本已装包失败: " + err.Error()
			finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
			return
		}
		if len(pkgs) == 0 {
			e := "未检出该版本已装包（可能已被系统外部变更），卸载中止"
			finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
			return
		}
		for _, pkg := range pkgs {
			if !validatePackageName(storeenv.ManagerDistro, pkg) {
				e := "包名不在 distro 白名单内: " + pkg
				finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
				return
			}
			out, rerr := s.pack.Remove(ctx, family, pkg)
			ring.append(out)
			if rerr != nil {
				e := "移除包失败（" + pkg + "）: " + rerr.Error()
				finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
				return
			}
		}
		finish(storeenv.TaskSucceeded, nil, ring.String(), nil, nil)
		return
	}
	// 安装 / 升级：发行版自带版本走发行版仓库不代配；其余轨道内版本先代配 sury 源。
	plat := s.phpPlatform(ctx)
	if !plat.Supported {
		reason := plat.SupportedReason
		if reason == "" {
			reason = "unsupported_distro"
		}
		e := "PHP 版本安装不受支持：" + reason
		finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
		return
	}
	if plat.DistroVersion == "" || plat.DistroVersion != phpVer {
		summary, changed, serr := s.pack.EnsureSuryRepo(ctx)
		if summary != "" {
			ring.append("[vendor-repo] " + summary)
		}
		if serr != nil {
			e := "sury 源代配失败: " + serr.Error()
			finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
			return
		}
		if changed {
			s.recordSuryRepoAudit(ctx, task, family, summary)
		}
	}
	out, err := s.pack.RefreshIndex(ctx, family)
	ring.append(out)
	if err != nil {
		e := "刷新包索引失败: " + err.Error()
		finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
		return
	}
	pkg := "php" + phpVer + "-fpm"
	out, err = s.pack.Install(ctx, family, pkg)
	ring.append(out)
	if err != nil {
		e := "安装 " + pkg + " 失败: " + err.Error()
		finish(storeenv.TaskFailed, &e, ring.String(), nil, nil)
		return
	}
	finish(storeenv.TaskSucceeded, nil, ring.String(), nil, nil)
}

// ecReasonCode 提取 ENV_015 data.reason（guard 输出尾部注记）。
func ecReasonCode(ec *errcode.Error) string {
	if ec == nil {
		return "usage_unknown"
	}
	if d, ok := ec.Data().(map[string]any); ok {
		if r, ok := d["reason"].(string); ok && r != "" {
			return r
		}
	}
	return "usage_unknown"
}

// recordSuryRepoAudit sury 源代配审计（env_repo_configured detail +repo=sury）。
func (s *Service) recordSuryRepoAudit(ctx context.Context, task storeenv.Task, family, summary string) {
	e := audit.Entry{
		ActorName: task.RequestedBy, Category: audit.CategoryChange,
		Action: AuditActionEnvRepoConfigured, ObjectType: ObjectTypeEnv, ObjectID: storeenv.EnvPHPFPM,
		Detail: map[string]any{
			"envType": storeenv.EnvPHPFPM, "family": family, "repo": "sury",
			"summary": summary, "path": SuryListPath,
		},
		Result: audit.ResultSuccess, Source: audit.SourceWeb,
	}
	if err := s.audit(ctx, e); err != nil {
		if err := s.audit(ctx, e); err != nil {
			slog.WarnContext(ctx, "envmgmt: sury repo audit degraded", "err", err)
		}
	}
}

// ---- 按版本寻址：公共解析 ----

// resolvePHPVersionParam 解析可选 phpVersion（D-36）：非 php_fpm 环境携带 →
// AUTH_012；格式非法 → AUTH_012；php_fpm 缺省 = 默认版本（已装最高）；传入
// 未安装版本 → ENV_004 data={installed:false, phpVersion}。
func (s *Service) resolvePHPVersionParam(ctx context.Context, envType, requested string) (string, []envpack.PHPVersionFact, bool, bool, *errcode.Error) {
	requested = strings.TrimSpace(requested)
	if envType != storeenv.EnvPHPFPM {
		if requested != "" {
			return "", nil, true, false, errcode.ErrValidation.WithFields(errcode.Field(
				"phpVersion", "phpVersion 仅适用于 php_fpm 环境",
				"phpVersion is only applicable to the php_fpm environment"))
		}
		return "", nil, true, false, nil
	}
	if requested != "" && !phpVersionPattern.MatchString(requested) {
		return "", nil, true, false, phpVersionInvalidField(ctx)
	}
	facts, _, probeOK := s.installedPHPFacts(ctx)
	plat := s.phpPlatform(ctx)
	if requested != "" {
		if !probeOK {
			return "", facts, false, plat.Supported, errcode.ErrEnvNotInstalled.WithData(map[string]any{
				"installed": false, "phpVersion": requested})
		}
		found := false
		for _, f := range facts {
			if f.Version == requested {
				found = true
				break
			}
		}
		if !found {
			return "", facts, probeOK, plat.Supported, errcode.ErrEnvNotInstalled.WithData(map[string]any{
				"installed": false, "phpVersion": requested})
		}
		return requested, facts, probeOK, plat.Supported, nil
	}
	return phpHighestVersion(facts), facts, probeOK, plat.Supported, nil
}

// resolveServiceUnit 按可选 phpVersion 解析服务单元（ServiceOp 用）。
func (s *Service) resolveServiceUnit(ctx context.Context, envType, requested string) (string, *errcode.Error) {
	requested = strings.TrimSpace(requested)
	if requested == "" {
		return "", nil
	}
	if envType != storeenv.EnvPHPFPM {
		return "", errcode.ErrValidation.WithFields(errcode.Field(
			"phpVersion", "phpVersion 仅适用于 php_fpm 环境",
			"phpVersion is only applicable to the php_fpm environment"))
	}
	if !phpVersionPattern.MatchString(requested) {
		return "", phpVersionInvalidField(ctx)
	}
	facts, _, ok := s.installedPHPFacts(ctx)
	if !ok {
		return "", errcode.ErrEnvNotInstalled.WithData(map[string]any{
			"installed": false, "phpVersion": requested})
	}
	for _, f := range facts {
		if f.Version == requested {
			return phpFPMUnit(requested), nil
		}
	}
	return "", errcode.ErrEnvNotInstalled.WithData(map[string]any{
		"installed": false, "phpVersion": requested})
}

// validatePackagePHPVersion 包操作的可选 phpVersion（D-36 ④）：格式 / 组合 /
// 已装校验；并返回版本化包名前缀校验错误。
func (s *Service) validatePackagePHPVersion(ctx context.Context, envType, phpVersion string) (string, *errcode.Error) {
	phpVersion = strings.TrimSpace(phpVersion)
	if phpVersion == "" {
		return "", nil
	}
	if envType != storeenv.EnvPHPFPM {
		return "", errcode.ErrValidation.WithFields(errcode.Field(
			"phpVersion", "phpVersion 仅适用于 php_fpm 环境",
			"phpVersion is only applicable to the php_fpm environment"))
	}
	if !phpVersionPattern.MatchString(phpVersion) {
		return "", phpVersionInvalidField(ctx)
	}
	facts, _, ok := s.installedPHPFacts(ctx)
	if !ok {
		return "", errcode.ErrEnvNotInstalled.WithData(map[string]any{
			"installed": false, "phpVersion": phpVersion})
	}
	for _, f := range facts {
		if f.Version == phpVersion {
			return phpVersion, nil
		}
	}
	return "", errcode.ErrEnvNotInstalled.WithData(map[string]any{
		"installed": false, "phpVersion": phpVersion})
}

// checkVersionedPackageName 带 phpVersion 的包操作要求包名带同一版本段
// （php{X.Y}-<名>），否则 AUTH_012 field=packageName。
func checkVersionedPackageName(phpVersion, pkg string) bool {
	if phpVersion == "" {
		return true
	}
	return strings.HasPrefix(pkg, "php"+phpVersion+"-")
}

// phpUnitActive 查询版本服务运行态（profile/config apply 用）。
func (s *Service) phpUnitDetail(ctx context.Context, unit string) (active bool) {
	if s.sysd == nil || unit == "" {
		return false
	}
	d, err := s.sysd.GetUnit(ctx, unit)
	if err != nil {
		return false
	}
	return d.LoadState != "not-found" && d.LoadState != "" && d.ActiveState == "active"
}

// resolveProfilePHP 解析 profile 响应的 PHP 版本附加字段。
func (s *Service) resolveProfilePHP(ctx context.Context, envType, requested string) (*string, []PHPVersionProfileItem, *string, *bool, string, *errcode.Error) {
	ver, facts, probeOK, multi, ec := s.resolvePHPVersionParam(ctx, envType, requested)
	if ec != nil {
		return nil, nil, nil, nil, "", ec
	}
	if envType != storeenv.EnvPHPFPM {
		return nil, []PHPVersionProfileItem{}, nil, nil, "", nil
	}
	defaultVer := phpHighestVersion(facts)
	items := make([]PHPVersionProfileItem, 0, len(facts))
	for _, f := range facts {
		items = append(items, PHPVersionProfileItem{
			Version: f.Version, Installed: true, Default: f.Version == defaultVer,
		})
	}
	var verPtr, defPtr *string
	if ver != "" {
		v := ver
		verPtr = &v
	}
	if defaultVer != "" {
		d := defaultVer
		defPtr = &d
	}
	m := multi
	_ = probeOK
	return verPtr, items, defPtr, &m, ver, nil
}
