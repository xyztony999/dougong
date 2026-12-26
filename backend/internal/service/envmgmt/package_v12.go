package envmgmt

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/envpack"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeenv "github.com/dougong/dougong/backend/internal/store/envmgmt"
)

// v1.12 包管理增强与配置历史回看（api-env-mgmt.md v1.12，D-37~D-40）：
// 包更新检测、依赖树、包清单 CSV 导出、配置历史快照留存与回看。

// AuditActionEnvPackageExported 包清单导出审计动作码（v1.12，§3.4）。
const AuditActionEnvPackageExported = "env_package_exported"

// validatePackagePHPVersionFor 按解析前 manager 做可选 phpVersion 校验（v1.12）：
// pecl 通道的「版本未装」交由 ensurePeclReady 以 ENV_016 version_not_installed
// 拒绝（同 ENV_004 语义但 pecl 同步前置，D-38）；其余管理器沿用既有 ENV_004。
func (s *Service) validatePackagePHPVersionFor(ctx context.Context, envType, manager, phpVersion string) (string, *errcode.Error) {
	pv := strings.TrimSpace(phpVersion)
	if pv == "" {
		return "", nil
	}
	if manager == storeenv.ManagerPecl && envType != storeenv.EnvPHPFPM {
		return "", errcode.ErrValidation.WithFields(errcode.Field(
			"manager", "包管理器与该环境不匹配", "Package manager does not match this environment"))
	}
	if envType != storeenv.EnvPHPFPM {
		return "", errcode.ErrValidation.WithFields(errcode.Field(
			"phpVersion", "phpVersion 仅适用于 php_fpm 环境",
			"phpVersion is only applicable to the php_fpm environment"))
	}
	if !phpVersionPattern.MatchString(pv) {
		return "", phpVersionInvalidField(ctx)
	}
	if manager == storeenv.ManagerPecl {
		return pv, nil // 版本是否已装由 pecl 前置返回 ENV_016
	}
	return s.validatePackagePHPVersion(ctx, envType, pv)
}

// ---- PECL 通道前置 ----

func errPeclUnavailable(ctx context.Context, envType, phpVersion, reason string) *errcode.Error {
	return errcode.ErrEnvPeclUnavailable.WithData(map[string]any{
		"envType": envType, "phpVersion": phpVersion, "reason": reason})
}

// ensurePeclReady pecl 通道前置（D-38）：仅 Debian/Ubuntu（unsupported_distro）
// → 所选 PHP 版本已装（version_not_installed）→ 构建工具链 cc/make
// （build_tools_missing）→ pecl 命令可用（缺失时尝试经发行版通道补装
// php-pear，仍失败 → pecl_tool_missing）。返回解析后的 PHP 版本。
func (s *Service) ensurePeclReady(ctx context.Context, envType, phpVersion string) (string, *errcode.Error) {
	plat := s.phpPlatform(ctx)
	if !plat.Supported {
		return "", errPeclUnavailable(ctx, envType, phpVersion, "unsupported_distro")
	}
	facts, _, ok := s.installedPHPFacts(ctx)
	ver := strings.TrimSpace(phpVersion)
	if ver == "" {
		if !ok || len(facts) == 0 {
			return "", errPeclUnavailable(ctx, envType, phpVersion, "version_not_installed")
		}
		ver = phpHighestVersion(facts)
	} else {
		found := false
		if ok {
			for _, f := range facts {
				if f.Version == ver {
					found = true
					break
				}
			}
		}
		if !found {
			return "", errPeclUnavailable(ctx, envType, ver, "version_not_installed")
		}
	}
	if ok2, reason := s.pack.PeclPrerequisiteCheck(ctx, ver); !ok2 {
		if reason == "" {
			reason = "build_tools_missing"
		}
		return "", errPeclUnavailable(ctx, envType, ver, reason)
	}
	if !s.pack.ProbePecl(ctx) {
		ch := s.pack.DetectChannel()
		family := ch.Family
		if family == "" {
			family = "apt"
		}
		if _, err := s.pack.EnsurePeclPrereqs(ctx, family, ver); err != nil || !s.pack.ProbePecl(ctx) {
			return "", errPeclUnavailable(ctx, envType, ver, "pecl_tool_missing")
		}
	}
	return ver, nil
}

// peclAvailable 清单 managers[] 的 pecl 可用性（只读、无副作用）：平台支持 +
// 所选/默认 PHP 版本已装 + pecl 命令可检出。
func (s *Service) peclAvailable(ctx context.Context, phpVersion string) bool {
	plat := s.phpPlatform(ctx)
	if !plat.Supported {
		return false
	}
	facts, _, ok := s.installedPHPFacts(ctx)
	if !ok || len(facts) == 0 {
		return false
	}
	if strings.TrimSpace(phpVersion) != "" {
		found := false
		for _, f := range facts {
			if f.Version == strings.TrimSpace(phpVersion) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return s.pack.ProbePecl(ctx)
}

// ---- 包更新检测（D-37）----

// PackageUpdateItemDTO upgrade-check items[] 项（三态：true 有新版本 / false
// 已是最新 / null 无法判断）。
type PackageUpdateItemDTO struct {
	PackageName      string  `json:"packageName"`
	Current          string  `json:"current"`
	Latest           *string `json:"latest"`
	UpgradeAvailable *bool   `json:"upgradeAvailable"`
	Note             *string `json:"note"`
}

// PackageUpgradeCheckData GET /env/package/upgrade-check 响应。
type PackageUpgradeCheckData struct {
	EnvType     string                 `json:"envType"`
	Manager     string                 `json:"manager"`
	PHPVersion  *string                `json:"phpVersion"`
	CheckedAt   string                 `json:"checkedAt"`
	IndexBased  bool                   `json:"indexBased"`
	Items       []PackageUpdateItemDTO `json:"items"`
	Note        *string                `json:"note"`
	GeneratedAt string                 `json:"generatedAt"`
}

// PackageUpgradeCheck GET /env/package/upgrade-check：用户主动查询，结果不缓存
// 不入库；检查失败/超时/输出不可解析且全部通道不可判定 → ENV_018。
func (s *Service) PackageUpgradeCheck(ctx context.Context, envType, manager string, phpVersion ...string) (*PackageUpgradeCheckData, error) {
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
	cctx, cancel := context.WithTimeout(ctx, PkgUpdateCheckTimeout)
	defer cancel()
	items, err := s.pack.PackageUpgradeCheck(cctx, envType, pc.manager, pc.phpVersion)
	if err != nil {
		return nil, errcode.ErrEnvPackageUpdateCheckFailed.WithData(map[string]any{
			"envType": envType, "manager": pc.manager,
			"reason": i18n.T(ctx,
				"更新检测命令执行失败或超时："+firstLineOf(err.Error()),
				"Update check command failed or timed out: "+firstLineOf(err.Error()))})
	}
	out := make([]PackageUpdateItemDTO, 0, len(items))
	seen := map[string]bool{}
	for _, it := range items {
		if pc.manager == storeenv.ManagerDistro {
			if !phpDisplayPackage(pc.family, it.PackageName) {
				continue
			}
			if pv != "" && !strings.HasPrefix(it.PackageName, "php"+pv+"-") {
				continue
			}
		}
		if seen[it.PackageName] {
			continue
		}
		seen[it.PackageName] = true
		out = append(out, PackageUpdateItemDTO{
			PackageName: it.PackageName, Current: it.Current,
			Latest: it.Latest, UpgradeAvailable: it.UpgradeAvailable, Note: it.Note,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PackageName < out[j].PackageName })
	now := formatTS(s.clock())
	data := &PackageUpgradeCheckData{
		EnvType: envType, Manager: pc.manager, CheckedAt: now,
		IndexBased: pc.manager == storeenv.ManagerDistro,
		Items:      out, GeneratedAt: now,
	}
	if pc.manager == storeenv.ManagerPecl && pc.phpVersion != "" {
		v := pc.phpVersion
		data.PHPVersion = &v
	} else if pv != "" {
		v := pv
		data.PHPVersion = &v
	}
	if pc.manager == storeenv.ManagerDistro {
		note := i18n.T(ctx, "基于本机包索引", "Based on the local package index")
		data.Note = &note
	}
	return data, nil
}

// ---- 依赖树（D-39）----

// PackageTreeNodeDTO 依赖树节点。
type PackageTreeNodeDTO struct {
	Name         string               `json:"name"`
	Version      string               `json:"version"`
	Depth        int                  `json:"depth"`
	Dependencies []PackageTreeNodeDTO `json:"dependencies"`
}

// PackageTreeData GET /env/package/tree 响应。
type PackageTreeData struct {
	EnvType     string             `json:"envType"`
	Manager     string             `json:"manager"`
	PHPVersion  *string            `json:"phpVersion"`
	Root        PackageTreeNodeDTO `json:"root"`
	Truncated   bool               `json:"truncated"`
	Note        *string            `json:"note"`
	GeneratedAt string             `json:"generatedAt"`
}

// PackageTree GET /env/package/tree：只读依赖树（上限 深度 10 / 节点 500，
// 超出 truncated=true；不可得渠道返回根节点 + note 如实降级；查询失败 ENV_017）。
func (s *Service) PackageTree(ctx context.Context, envType, manager, packageName string, phpVersion ...string) (*PackageTreeData, error) {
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
	if _, installed := s.installedPackageVersion(ctx, pc, packageName); !installed {
		return nil, errcodePackageNotInstalled(packageName)
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	root, truncated, note, err := s.pack.PackageDependencyTree(cctx, envType, pc.manager, pc.phpVersion, packageName,
		PkgTreeMaxDepth, PkgTreeMaxNodes)
	if err != nil {
		return nil, errcode.ErrEnvPackageTreeFailed.WithData(map[string]any{
			"envType": envType, "manager": pc.manager, "packageName": packageName,
			"reason": i18n.T(ctx,
				"依赖树查询失败："+firstLineOf(err.Error()),
				"Dependency tree query failed: "+firstLineOf(err.Error()))})
	}
	data := &PackageTreeData{
		EnvType: envType, Manager: pc.manager,
		Root:        treeNodeDTO(root),
		Truncated:   truncated,
		GeneratedAt: formatTS(s.clock()),
	}
	if pc.manager == storeenv.ManagerPecl && pc.phpVersion != "" {
		v := pc.phpVersion
		data.PHPVersion = &v
	} else if pv != "" {
		v := pv
		data.PHPVersion = &v
	}
	if note != "" {
		data.Note = &note
	}
	return data, nil
}

func treeNodeDTO(n envpack.TreeNode) PackageTreeNodeDTO {
	deps := make([]PackageTreeNodeDTO, 0, len(n.Dependencies))
	for _, c := range n.Dependencies {
		deps = append(deps, treeNodeDTO(c))
	}
	return PackageTreeNodeDTO{Name: n.Name, Version: n.Version, Depth: n.Depth, Dependencies: deps}
}

// ---- 包清单 CSV 导出（D-39）----

// PackageExportResult 导出结果（handler 写出 CSV 流，不套 JSON 包络）。
type PackageExportResult struct {
	Filename string
	Content  []byte
}

// PackageExport GET /env/package/export（仅 admin）：复用 package/list 清单查询
// （不联网，只读本机事实源）→ CSV（UTF-8，表头 envType,manager,packageName,version，
// 按包名升序）→ 写审计 env_package_exported（写出前记，结果 success/failure）。
func (s *Service) PackageExport(ctx context.Context, actor *authsvc.Identity, envType, manager string, phpVersion ...string) (*PackageExportResult, error) {
	pv := firstOpt(phpVersion)
	auditDetail := map[string]any{"envType": envType, "manager": manager}
	record := func(result string, extra map[string]any) {
		d := map[string]any{}
		for k, v := range auditDetail {
			d[k] = v
		}
		for k, v := range extra {
			d[k] = v
		}
		e := auditEntry(actor, AuditActionEnvPackageExported, ObjectTypeEnv, envType, d)
		e.Result = result
		if err := s.audit(ctx, e); err != nil {
			if rerr := s.audit(ctx, e); rerr != nil {
				slog.WarnContext(ctx, "envmgmt: export audit degraded", "err", rerr)
			}
		}
	}
	data, err := s.PackageList(ctx, envType, manager, pv)
	if err != nil {
		record(audit.ResultFailure, map[string]any{"error": errSymbol(err)})
		return nil, err
	}
	auditDetail["manager"] = data.Manager
	if pv != "" {
		auditDetail["phpVersion"] = pv
	}
	rows := append([]PackageEntryDTO(nil), data.Packages...)
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if werr := w.Write([]string{"envType", "manager", "packageName", "version"}); werr != nil {
		record(audit.ResultFailure, map[string]any{"error": werr.Error()})
		return nil, werr
	}
	for _, p := range rows {
		if werr := w.Write([]string{envType, data.Manager, p.Name, p.Version}); werr != nil {
			record(audit.ResultFailure, map[string]any{"error": werr.Error()})
			return nil, werr
		}
	}
	w.Flush()
	if werr := w.Error(); werr != nil {
		record(audit.ResultFailure, map[string]any{"error": werr.Error()})
		return nil, werr
	}
	record(audit.ResultSuccess, map[string]any{"count": len(rows)})
	filename := fmt.Sprintf("dougong-packages-%s-%s-%s.csv", envType, data.Manager,
		s.clock().UTC().Format("20060102-150405"))
	return &PackageExportResult{Filename: filename, Content: buf.Bytes()}, nil
}

func errSymbol(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Symbol()
	}
	return err.Error()
}

// ---- 配置历史快照（D-40）----

// ConfigHistoryItemDTO GET /env/config-history/list items[] 项（不含 content）。
type ConfigHistoryItemDTO struct {
	ID        int64  `json:"id"`
	SavedAt   string `json:"savedAt"`
	SavedBy   string `json:"savedBy"`
	Source    string `json:"source"`
	SizeBytes int64  `json:"sizeBytes"`
	Sha256    string `json:"sha256"`
}

// ConfigHistoryListData GET /env/config-history/list 响应。
type ConfigHistoryListData struct {
	EnvType     string                 `json:"envType"`
	FileID      string                 `json:"fileId"`
	PHPVersion  *string                `json:"phpVersion"`
	Items       []ConfigHistoryItemDTO `json:"items"`
	Total       int                    `json:"total"`
	GeneratedAt string                 `json:"generatedAt"`
}

// ConfigHistoryContentData GET /env/config-history/content 响应。
type ConfigHistoryContentData struct {
	HistoryID int64  `json:"historyId"`
	SavedAt   string `json:"savedAt"`
	SavedBy   string `json:"savedBy"`
	Source    string `json:"source"`
	SizeBytes int64  `json:"sizeBytes"`
	Sha256    string `json:"sha256"`
	Content   string `json:"content"`
}

// resolveConfigHistoryScope 校验环境/文件/PHP 版本组合（§B config-history 前置）。
// 返回归一后的 phpVersion 桶与响应回显值。
func (s *Service) resolveConfigHistoryScope(ctx context.Context, envType, fileID, phpVersion string) (bucket string, resp *string, ec *errcode.Error) {
	if CatalogByType(envType) == nil {
		return "", nil, errcodeInvalidEnvType()
	}
	resolvedVer, _, _, _, verr := s.resolvePHPVersionParam(ctx, envType, phpVersion)
	if verr != nil {
		return "", nil, verr
	}
	if envType != storeenv.EnvPHPFPM {
		ch := s.pack.DetectChannel()
		if ch.Available {
			if entry := CatalogByType(envType); entry != nil {
				if _, inst, ok := s.probeInstalled(ctx, entry, ch.Family); ok && !inst {
					return "", nil, errcodeNotInstalled()
				}
			}
		}
		resolvedVer = ""
	}
	if _, ok := s.fileByID(envType, fileID, resolvedVer); !ok {
		return "", nil, errcode.ErrEnvConfigUnavailable.WithData(map[string]any{
			"reason": i18n.T(ctx, "未知配置文件", "Unknown configuration file"), "fileId": fileID})
	}
	if envType == storeenv.EnvPHPFPM && resolvedVer != "" {
		v := resolvedVer
		return resolvedVer, &v, nil
	}
	return "", nil, nil
}

// ConfigHistoryList GET /env/config-history/list（两角色可看）。
func (s *Service) ConfigHistoryList(ctx context.Context, envType, fileID, phpVersion string) (*ConfigHistoryListData, error) {
	bucket, respPV, ec := s.resolveConfigHistoryScope(ctx, envType, fileID, phpVersion)
	if ec != nil {
		return nil, ec
	}
	metas, err := s.store.ConfigHistory().ListByFile(ctx, envType, fileID, bucket, ConfigHistoryKeep)
	if err != nil {
		return nil, fmt.Errorf("envmgmt: config history list: %w", err)
	}
	items := make([]ConfigHistoryItemDTO, 0, len(metas))
	for _, m := range metas {
		items = append(items, ConfigHistoryItemDTO{
			ID: m.ID, SavedAt: formatTS(m.SavedAt), SavedBy: m.SavedBy,
			Source: m.Source, SizeBytes: m.SizeBytes, Sha256: m.Sha256,
		})
	}
	return &ConfigHistoryListData{
		EnvType: envType, FileID: fileID, PHPVersion: respPV,
		Items: items, Total: len(items), GeneratedAt: formatTS(s.clock()),
	}, nil
}

// ConfigHistoryContent GET /env/config-history/content（两角色可看；historyId
// 必须属于所查环境+文件（+PHP 版本），否则 ENV_019）。
func (s *Service) ConfigHistoryContent(ctx context.Context, envType, fileID, phpVersion string, historyID int64) (*ConfigHistoryContentData, error) {
	bucket, _, ec := s.resolveConfigHistoryScope(ctx, envType, fileID, phpVersion)
	if ec != nil {
		return nil, ec
	}
	h, err := s.store.ConfigHistory().GetContent(ctx, envType, fileID, bucket, historyID)
	if errors.Is(err, storeenv.ErrConfigHistoryNotFound) {
		return nil, errcode.ErrEnvConfigHistoryNotFound.WithData(map[string]any{
			"envType": envType, "fileId": fileID, "historyId": historyID})
	}
	if err != nil {
		return nil, fmt.Errorf("envmgmt: config history content: %w", err)
	}
	return &ConfigHistoryContentData{
		HistoryID: h.ID, SavedAt: formatTS(h.SavedAt), SavedBy: h.SavedBy,
		Source: h.Source, SizeBytes: h.SizeBytes, Sha256: h.Sha256, Content: h.Content,
	}, nil
}

// recordConfigHistory 保存管线后置快照留存（I-22）：所有被写入文件的快照 insert
// 与裁剪在同一 DB 事务；失败捕获后不回滚已落盘文件，返回 false（historyRecorded）。
func (s *Service) recordConfigHistory(ctx context.Context, actor *authsvc.Identity,
	envType, phpVersion, source string, items []saveItem) bool {
	if len(items) == 0 {
		return false
	}
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		slog.WarnContext(ctx, "envmgmt: config history begin tx", "err", err)
		return false
	}
	defer func() { _ = tx.Rollback() }()
	now := s.clock()
	var pv *string
	if envType == storeenv.EnvPHPFPM && phpVersion != "" {
		v := phpVersion
		pv = &v
	}
	for _, it := range items {
		sum := sha256.Sum256(it.content)
		h := storeenv.ConfigHistory{
			EnvType: envType, FileID: it.file.ID, PHPVersion: pv,
			FilePath: it.file.Path, Content: string(it.content),
			SizeBytes: int64(len(it.content)), Sha256: hex.EncodeToString(sum[:]),
			Source: source, SavedBy: actorName(actor), SavedAt: now,
		}
		if _, err := tx.ConfigHistory().Insert(ctx, h); err != nil {
			slog.WarnContext(ctx, "envmgmt: config history insert", "err", err)
			return false
		}
		if err := tx.ConfigHistory().Trim(ctx, envType, it.file.ID, phpVersion, ConfigHistoryKeep); err != nil {
			slog.WarnContext(ctx, "envmgmt: config history trim", "err", err)
			return false
		}
	}
	if err := tx.Commit(); err != nil {
		slog.WarnContext(ctx, "envmgmt: config history commit", "err", err)
		return false
	}
	return true
}

// parseHistoryID 解析 query historyId（缺失/非法 → AUTH_012 field=historyId）。
func parseHistoryID(raw string) (int64, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return 0, errcode.ErrValidation.WithFields(errcode.Field(
			"historyId", "historyId 必填", "historyId is required"))
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id <= 0 {
		return 0, errcode.ErrValidation.WithFields(errcode.Field(
			"historyId", "historyId 不合法", "Invalid historyId"))
	}
	return id, nil
}
