package serversecurity

import (
	"context"
	"regexp"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// update.go 承载系统安全更新（FR-17/FR-18）：通道探测、安全更新口径拆分、
// 索引刷新（管理员显式联网 R-09 例外）、安装基准校验与任务受理。

// packageNamePattern 是包名白名单（^[a-z0-9][a-z0-9+.-]{0,127}$）。
var packageNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]{0,127}$`)

// channelInfo 探测系统包通道（不可用 → SEC_036）。
func (s *Service) channelInfo() (SystemChannelInfo, *errcode.Error) {
	if s.pkg == nil {
		return SystemChannelInfo{}, secPackageChannelUnavailable("package_channel_not_wired")
	}
	ch := s.pkg.DetectSystemChannel()
	if !ch.Available {
		return ch, secPackageChannelUnavailable(ch.Reason)
	}
	switch ch.Family {
	case PackageManagerApt, PackageManagerDnf, PackageManagerYum:
	default:
		return ch, secPackageChannelUnavailable("unsupported_package_manager")
	}
	return ch, nil
}

// isSecurityUpgrade 按 §4.6.1 口径判定安全更新：通道 IsSecurity，或 apt 候选
// 来源套件以 -security 结尾 / Origin 为 Debian-Security / Ubuntu 安全源。
func isSecurityUpgrade(p UpgradablePackage, family string) bool {
	if p.IsSecurity {
		return true
	}
	if family == PackageManagerApt {
		src := strings.ToLower(strings.TrimSpace(p.Source))
		if strings.HasSuffix(src, "-security") || src == "debian-security" || src == "security" {
			return true
		}
		origin := strings.ToLower(strings.TrimSpace(p.Origin))
		if origin == "debian-security" || origin == "ubuntu security" ||
			(strings.Contains(origin, "ubuntu") && strings.Contains(origin, "security")) {
			return true
		}
	}
	return false
}

// buildSecurityUpdateList 把通道返回的可升级包按口径拆分为安全更新与普通更新计数。
func (s *Service) buildSecurityUpdateList(family string, items []UpgradablePackage) *SecurityUpdateListData {
	sec := make([]SecurityUpdatePackage, 0)
	other := 0
	for _, it := range items {
		if !isSecurityUpgrade(it, family) {
			other++
			continue
		}
		source := strings.TrimSpace(it.Source)
		if source == "" {
			source = strings.TrimSpace(it.Origin)
		}
		var summary *string
		if s := strings.TrimSpace(it.Summary); s != "" {
			v := s
			summary = &v
		}
		sec = append(sec, SecurityUpdatePackage{
			Name: it.Name, CurrentVersion: it.CurrentVersion,
			CandidateVersion: it.CandidateVersion, Source: source, Summary: summary,
		})
	}
	return &SecurityUpdateListData{
		Manager: family, SecurityUpdates: sec,
		OtherUpgradableCount: other, CheckedAt: s.now(),
	}
}

// UpdateList GET /security/update/list（FR-17）：只读本机索引（不联网、不缓存）。
func (s *Service) UpdateList(ctx context.Context) (*SecurityUpdateListData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	ch, cerr := s.channelInfo()
	if cerr != nil {
		return nil, cerr
	}
	items, err := s.pkg.ListUpgradable(ctx)
	if err != nil {
		return nil, secPackageQueryFailed("", sanitizeText(err.Error(), 200))
	}
	return s.buildSecurityUpdateList(ch.Family, items), nil
}

// UpdateRefresh POST /security/update/refresh（FR-17）：管理员显式联网刷新索引
// 并重新查询（R-09 用户主动例外）。
func (s *Service) UpdateRefresh(ctx context.Context, actor *authsvc.Identity, req ConfirmRequest) (*SecurityUpdateListData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	ch, cerr := s.channelInfo()
	if cerr != nil {
		return nil, cerr
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItem("refresh_index", riskMsgRefreshIndex,
			"The local package index will be refreshed over the network (network connection required)")}
		return nil, confirmError(risks, false, false)
	}
	if err := s.pkg.RefreshIndex(ctx); err != nil {
		return nil, secPackageQueryFailed(errcode.ErrSecIndexRefreshFailed.Symbol(), sanitizeText(err.Error(), 200))
	}
	items, err := s.pkg.ListUpgradable(ctx)
	if err != nil {
		return nil, secPackageQueryFailed("", sanitizeText(err.Error(), 200))
	}
	list := s.buildSecurityUpdateList(ch.Family, items)
	s.recordAudit(ctx, actor, AuditActionSecurityUpdateIndexRefreshed, ObjectTypeSystemPackageIndex, "system", map[string]any{
		"manager": list.Manager, "securityUpdateCount": len(list.SecurityUpdates),
		"otherUpgradableCount": list.OtherUpgradableCount,
	}, "success")
	return list, nil
}

// UpdateInstall POST /security/update/install（FR-18 / FR-01）：服务端重新查询
// 安全更新清单为权威基准 → 包名校验 → 强确认 → 在途互斥 → 创建异步任务。
func (s *Service) UpdateInstall(ctx context.Context, actor *authsvc.Identity, req UpdateInstallRequest) (*UpdateInstallResult, error) {
	var fieldErrs []errcode.FieldError
	names := req.PackageNames
	if req.All && len(names) > 0 {
		fieldErrs = append(fieldErrs, fieldErr("packageNames", "all=true 与 packageNames 只能二选一", "all=true and packageNames are mutually exclusive"))
	}
	if !req.All && len(names) == 0 {
		fieldErrs = append(fieldErrs, fieldErr("packageNames", "请提供 packageNames 或设置 all=true", "provide packageNames or set all=true"))
	}
	if len(names) > MaxUpdatePackages {
		fieldErrs = append(fieldErrs, fieldErr("packageNames", "单次最多 200 个包", "at most 200 packages per request"))
	}
	if !req.All {
		seen := make(map[string]bool, len(names))
		for _, name := range names {
			if strings.TrimSpace(name) == "" {
				fieldErrs = append(fieldErrs, fieldErr("packageNames", "包名不能为空字符串", "package names must not be empty"))
				break
			}
			if seen[name] {
				fieldErrs = append(fieldErrs, fieldErr("packageNames", "包名列表包含重复项："+name, "duplicate package name: "+name))
				break
			}
			seen[name] = true
		}
	}
	if len(fieldErrs) > 0 {
		return nil, invalidParam(fieldErrs...)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	ch, cerr := s.channelInfo()
	if cerr != nil {
		return nil, cerr
	}
	items, err := s.pkg.ListUpgradable(ctx)
	if err != nil {
		return nil, secPackageQueryFailed("", sanitizeText(err.Error(), 200))
	}
	current := s.buildSecurityUpdateList(ch.Family, items)
	allowed := make(map[string]bool, len(current.SecurityUpdates))
	allNames := make([]string, 0, len(current.SecurityUpdates))
	for _, it := range current.SecurityUpdates {
		allowed[it.Name] = true
		allNames = append(allNames, it.Name)
	}
	var targets []string
	if req.All {
		targets = allNames
		if len(targets) == 0 {
			return nil, errcode.ErrSecNoSecurityUpdates
		}
	} else {
		invalid := make([]string, 0)
		var invalidFields []errcode.FieldError
		seen := make(map[string]bool, len(names))
		targets = make([]string, 0, len(names))
		for _, name := range names {
			if !packageNamePattern.MatchString(name) || !allowed[name] {
				if !seen[name] {
					seen[name] = true
					invalid = append(invalid, name)
					invalidFields = append(invalidFields, fieldErr("packageNames", "包名不合法或不在当前安全更新列表中："+name,
						"invalid package name or not in the current security update list: "+name))
				}
				continue
			}
			targets = append(targets, name)
		}
		if len(invalid) > 0 {
			return nil, errcode.ErrSecSecurityUpdateInvalid.WithData(map[string]any{
				"fields": invalidFields, "invalid": invalid,
			})
		}
		if len(targets) == 0 {
			return nil, errcode.ErrSecNoSecurityUpdates
		}
	}
	if len(targets) > MaxUpdatePackages {
		return nil, invalidParam(fieldErr("packageNames", "单次最多 200 个包", "at most 200 packages per request"))
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("security_update_install", riskMsgUpdateInstall,
			"System package updates cannot be rolled back automatically, may affect running services, and will not restart the system or services automatically",
			map[string]any{"packageCount": len(targets), "packages": targets})}
		return nil, confirmError(risks, false, false)
	}
	taskID, terr := s.createTask(ctx, actor, TaskActionSecurityUpdateInstall, targets)
	if terr != nil {
		return nil, terr
	}
	return &UpdateInstallResult{
		TaskID: taskID, Action: TaskActionSecurityUpdateInstall,
		Status: TaskStatusPending, PackageNames: targets,
	}, nil
}
