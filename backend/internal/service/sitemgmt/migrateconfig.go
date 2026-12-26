package sitemgmt

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/nginxx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// SiteMigrationService（v3.6 D-36，api-site-mgmt.md §4.2.4 site/migrate-config）：
// 未加载 nginx 站点配置块（单站点独占文件）一键迁移到已加载可写目录。快照 →
// rename（EXDEV 回退复制+原子改名+删源）→ nginx -t（失败移回）→ 重映射证书
// deploy_prev_refs 键 → 清理快照 → reload → 审计。

func migrationReject(reason string, extra map[string]any) error {
	data := map[string]any{"reason": reason}
	for k, v := range extra {
		data[k] = v
	}
	return errcode.ErrConfigMigrationRejected.WithData(data)
}

func migrationFailed(reason string, extra map[string]any) error {
	data := map[string]any{"reason": reason}
	for k, v := range extra {
		data[k] = v
	}
	return errcode.ErrConfigMigrationFailed.WithData(data)
}

// moveFileOS 移动文件：优先原子 rename；失败回退「读入 → 目标目录原子写 →
// 删除源」（EXDEV 跨设备迁移语义）。
func moveFileOS(from, to string) error {
	if err := os.Rename(from, to); err == nil {
		return nil
	}
	raw, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := writeFileAtomicOS(to, raw, 0o644); err != nil {
		return err
	}
	if err := os.Remove(from); err != nil {
		_ = os.Remove(to)
		return err
	}
	return nil
}

// MigrateConfig POST /sites/site/migrate-config（admin+CSRF；v3.6 D-36）。
func (s *Service) MigrateConfig(ctx context.Context, actor *authsvc.Identity, req MigrateConfigRequest) (*MigrateConfigData, error) {
	if _, _, err := parseSiteID(req.SiteID); err != nil {
		return nil, err
	}
	s.migrateMu.Lock()
	defer s.migrateMu.Unlock()

	scan, err := s.scanSites(ctx)
	if err != nil {
		return nil, err
	}
	rawEntry := scan.Find(req.SiteID)
	if rawEntry == nil {
		return nil, errcode.ErrSiteNotFound
	}
	if isNonSiteConf(rawEntry.File) {
		return nil, migrationReject("panel_owned", nil)
	}
	managed, err := s.managedView(ctx, scan)
	if err != nil {
		return nil, err
	}
	var entry *SiteEntry
	for i := range managed {
		if managed[i].SiteID == req.SiteID {
			e := managed[i]
			entry = &e
			break
		}
	}
	if entry == nil {
		return nil, errcode.ErrSiteNotFound
	}
	if webServerOf(entry) != WebServerNginx {
		return nil, migrationReject("unsupported_backend", map[string]any{
			"otherBackend": webServerOf(entry)})
	}
	if err := s.requireNginx(); err != nil {
		return nil, err
	}
	report := s.includeReport()
	if report.Status != CoverageStatusOK {
		return nil, migrationReject("coverage_not_ok", map[string]any{
			"coverageStatus": report.Status})
	}
	if nginxx.FileLoaded(report, entry.File) {
		return nil, migrationReject("already_loaded", nil)
	}
	if isNonSiteConf(entry.File) {
		return nil, migrationReject("panel_owned", nil)
	}
	// 文件独占：该来源文件内全部 server 块须属本站点聚合组。
	grp, gerr := groupOf(scan, entry.SiteID)
	if gerr != nil {
		return nil, gerr
	}
	grpIDs := map[string]bool{}
	for _, g := range grp {
		grpIDs[g.SiteID] = true
	}
	var otherSites []SiteRef
	for i := range scan.Entries {
		e := &scan.Entries[i]
		if e.File != entry.File || grpIDs[e.SiteID] || isNonSiteConf(e.File) {
			continue
		}
		otherSites = append(otherSites, SiteRef{
			SiteID: e.SiteID, ServerNames: nonEmpty(e.Block.ServerNames), WebServer: webServerOf(e)})
	}
	if otherSites == nil {
		otherSites = []SiteRef{}
	}
	if len(otherSites) > 0 {
		return nil, migrationReject("file_shared", map[string]any{"otherSites": otherSites})
	}
	// 目标目录：status=ok 下 writeDirCandidates（无候选 → SITE_031 no_writable_dir）。
	cands := s.writeDirCandidates(report)
	if len(cands) == 0 {
		return nil, migrationReject("no_writable_dir", map[string]any{
			"mainConf": report.MainConf, "dirs": s.coverageDirs(report)})
	}
	targetDir := cands[0]
	if filepath.Clean(filepath.Dir(entry.File)) == filepath.Clean(targetDir) {
		return nil, migrationReject("same_dir", nil)
	}
	baseName := filepath.Base(entry.File)
	if !nginxx.DirAcceptsFile(report, targetDir, baseName) {
		baseName = NewSiteFilePrefix + normalizeDomain(primaryOf(entry.Block.ServerNames)) + ".conf"
		if !nginxx.DirAcceptsFile(report, targetDir, baseName) {
			return nil, migrationReject("no_writable_dir", map[string]any{
				"mainConf": report.MainConf, "dirs": s.coverageDirs(report)})
		}
	}
	toFile := filepath.Join(targetDir, baseName)
	if s.gw.Exists(toFile) {
		return nil, migrationReject("target_exists", map[string]any{"toFile": toFile})
	}
	// 读取源文件原文 + 写前快照。
	orig, _, rerr := s.gw.ReadFile(entry.File)
	if rerr != nil {
		return nil, fmt.Errorf("site-mgmt migrate: read source %s: %w", entry.File, rerr)
	}
	bak, berr := s.backupPathFor(entry.File)
	if berr != nil {
		return nil, errcode.ErrSiteBackupFailed.WithData(ReasonData{Reason: berr.Error()})
	}
	if cerr := s.gw.CopyFile(entry.File, bak); cerr != nil {
		return nil, errcode.ErrSiteBackupFailed.WithData(ReasonData{Reason: cerr.Error()})
	}
	// 移动文件。
	if merr := moveFileOS(entry.File, toFile); merr != nil {
		if !s.gw.Exists(entry.File) {
			if rerr := s.gw.WriteFileAtomic(entry.File, []byte(orig)); rerr != nil {
				slog.ErrorContext(ctx, "site-mgmt migrate: restore source after move failure",
					"file", entry.File, "err", rerr)
			}
		}
		_ = s.gw.RemoveFile(toFile)
		return nil, migrationFailed("move_failed", map[string]any{
			"fromFile": entry.File, "toFile": toFile,
			"message": i18n.B("移动配置文件失败，文件已留在原位置",
				"Failed to move the configuration file; the file remains in its original location"),
		})
	}
	// nginx -t 校验；失败移回原路径。
	tr, terr := s.gw.TestConfig(ctx)
	if terr != nil {
		if rberr := moveFileOS(toFile, entry.File); rberr != nil {
			return nil, migrationFailed("rollback_failed", map[string]any{
				"fromFile": entry.File, "toFile": toFile,
				"message": i18n.B("配置校验通道不可用且移回原路径失败，当前文件位于新位置："+toFile,
					"The configuration test channel is unavailable and moving the file back failed; the file is now at: "+toFile),
			})
		}
		_ = s.gw.WriteFileAtomic(entry.File, []byte(orig))
		return nil, errcode.ErrNginxUnavailable.WithData(ReasonData{Reason: terr.Error()})
	}
	if !tr.OK {
		if rberr := moveFileOS(toFile, entry.File); rberr != nil {
			return nil, migrationFailed("rollback_failed", map[string]any{
				"fromFile": entry.File, "toFile": toFile,
				"message": i18n.B("nginx -t 校验失败且移回原路径失败，当前文件位于新位置："+toFile,
					"nginx -t validation failed and moving the file back failed; the file is now at: "+toFile),
			})
		}
		_ = s.gw.WriteFileAtomic(entry.File, []byte(orig))
		return nil, errcode.ErrNginxTestFailed.WithData(SiteErrorData{
			Errors: tr.Output, Diff: unifiedDiff(orig, orig),
		})
	}
	// 重映射 certificate.deploy_prev_refs 键（oldFile#i → newFile#i；失败不阻断）。
	warnings := []WarningItem{}
	rows, lerr := s.store.Cert().List(ctx)
	if lerr != nil {
		warnings = append(warnings, WarningItem{Kind: "cert_ref_remap_failed",
			Message: i18n.T(ctx, "读取证书列表失败，证书部署前引用键未重映射",
				"Failed to list certificates; certificate deployment reference keys were not remapped")})
	} else {
		oldPrefix := entry.File + "#"
		for _, row := range rows {
			if len(row.DeployPrevRefs) == 0 {
				continue
			}
			changed := false
			newRefs := make(map[string]storesitemgmt.DeployRef, len(row.DeployPrevRefs))
			for k, v := range row.DeployPrevRefs {
				if strings.HasPrefix(k, oldPrefix) {
					newRefs[toFile+"#"+strings.TrimPrefix(k, oldPrefix)] = v
					changed = true
				} else {
					newRefs[k] = v
				}
			}
			if !changed {
				continue
			}
			if uerr := s.store.Cert().ReplaceDeployPrevRefs(ctx, row.ID, newRefs); uerr != nil {
				slog.WarnContext(ctx, "site-mgmt migrate: remap deploy_prev_refs failed",
					"cert", row.ID, "err", uerr)
				warnings = append(warnings, WarningItem{Kind: "cert_ref_remap_failed",
					Message: i18n.T(ctx, "证书部署前引用键重映射失败（证书与站点配置不受影响）",
						"Failed to remap certificate deployment reference keys (certificates and site configuration are unaffected)")})
			}
		}
	}
	s.pruneBackups(ctx, entry.File)
	// mappings（聚合组内全部块旧→新标识，按序号升序）。
	sort.SliceStable(grp, func(i, j int) bool { return grp[i].Index < grp[j].Index })
	mappings := make([]SiteIDMapping, 0, len(grp))
	for _, g := range grp {
		mappings = append(mappings, SiteIDMapping{
			OldSiteID: buildSiteID(entry.File, g.Index),
			NewSiteID: buildSiteID(toFile, g.Index),
		})
	}
	newSiteID := buildSiteID(toFile, entry.Index)
	data := &MigrateConfigData{
		OldSiteID:  entry.SiteID,
		NewSiteID:  newSiteID,
		Mappings:   mappings,
		FromFile:   entry.File,
		ToFile:     toFile,
		TargetDir:  targetDir,
		BackupFile: bak,
		Reloaded:   true,
		Warnings:   warnings,
	}
	// reload（失败保留新位置 + SITE_004 语义）。
	reloadErr := s.reloadAfterWrite(ctx)
	reloaded := reloadErr == nil
	data.Reloaded = reloaded
	if reloadErr != nil {
		data.Output = reloadOutput(reloadErr)
	}
	s.auditAction(ctx, actor, AuditActionSiteConfigMigrated, ObjectTypeSite, entry.SiteID,
		map[string]any{
			"oldSiteId": entry.SiteID, "newSiteId": newSiteID,
			"fromFile": entry.File, "toFile": toFile, "reloaded": reloaded,
		}, true)
	if reloadErr != nil {
		return data, reloadErr
	}
	return data, nil
}
