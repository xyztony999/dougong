package sitemgmt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/service/fileman"
	storesitemgmt "github.com/dougong/dougong/backend/internal/store/sitemgmt"
)

// SiteRemoveService（v0.7，D-24/D-25/D-26，C-07-04/C-07-05）：移除预检 /
// 站点删除（面板创建）/ 移出管理与重新纳入（存量导入）编排。
//
// 职责划分（TrashIntake 契约）：本模块负责权限校验与「该目录确属该站点且
// 允许处理」的业务判断（no_root / multiple_roots / shared_root / protected
// 〔PANEL_OWNED_DIRS〕）；结构性校验、入站登记（trash_entry，source=site_mgmt）
// 与入站审计归 file-manager。网站根目录的唯一处理是经回收站移入（I-18：
// 本模块不直接删除网站根目录——不出现 os.RemoveAll）；移入动作只在 reload
// 成功后执行（先下线再移入：配置删除或重载失败时站点可能仍被 nginx 转发，
// 不冒然移走其文件）。

// removalAssess 是删除/移出/预检共用的前置评估结论（预检只读；执行时服务端
// 按同一函数重新校验，不信任预检——§4.2.4 跨接口复用规则）。
type removalAssess struct {
	scan       *ScanResult
	entry      *SiteEntry
	group      []*SiteEntry // 聚合组（同文件同 serverNames 全集，含停用块）
	origin     siteOrigin
	otherSites []SiteRef     // 文件内不属于本聚合组的其他站点（SITE_017 数据源）
	root       string        // 聚合组内首个非空 root（可空）
	deployed   []CertRefItem // 统一判据命中的已部署面板证书（D-26 守卫 = remove-preview deployedCerts）
}

// assessRemove 前置评估（I-08 寻址 → 聚合组 → 来源 → 文件独占信息 → 根目录 →
// 证书部署统一判据）。allowExcluded=true 仅供 unmanage 幂等重复提交——寻址
// 越过在管过滤（已登记站点不在在管视图，但重复移出须同一 exclusionId 幂等
// 成功）；preview/delete 仍以在管视图寻址（被移出站点视同不存在 → SITE_002）。
func (s *Service) assessRemove(ctx context.Context, siteID string, allowExcluded bool) (*removalAssess, error) {
	var entry *SiteEntry
	if allowExcluded {
		scan0, err := s.scanSites(ctx)
		if err != nil {
			return nil, err
		}
		entry = s.findInFullView(scan0, siteID)
		if entry == nil {
			return nil, errcode.ErrSiteNotFound
		}
	} else {
		var err error
		entry, err = s.resolveSite(ctx, siteID)
		if err != nil {
			return nil, err
		}
	}
	scan, err := s.scanSites(ctx)
	if err != nil {
		return nil, err
	}
	grp, err := groupOf(scan, entry.SiteID)
	if err != nil {
		return nil, err
	}
	a := &removalAssess{scan: scan, entry: entry, group: grp, origin: resolveOrigin(entry)}
	// 文件独占评估：文件内不属于本聚合组的块（跨聚合组才阻断整文件删除）。
	grpIDs := map[string]bool{}
	for _, g := range grp {
		grpIDs[g.SiteID] = true
	}
	for i := range scan.Entries {
		e := &scan.Entries[i]
		if e.File != entry.File || grpIDs[e.SiteID] || isNonSiteConf(e.File) {
			continue
		}
		a.otherSites = append(a.otherSites, SiteRef{SiteID: e.SiteID, ServerNames: nonEmpty(e.Block.ServerNames), WebServer: webServerOf(e)})
	}
	// 根目录：聚合组内首个非空 root（去空白）。
	for _, g := range grp {
		if r := strings.TrimSpace(g.Block.Root); r != "" {
			a.root = r
			break
		}
	}
	if a.otherSites == nil {
		a.otherSites = []SiteRef{}
	}
	// 证书部署（统一判据，Gate 1 W-02）：任一块 ssl_cert 命中 acme 证书
	// storage_path，或证书 deploy_prev_refs 含本站点块的键。
	if a.deployed, err = s.deployedCertsFor(ctx, grp); err != nil {
		return nil, err
	}
	return a, nil
}

// deployedCertsFor 统一判据（api §4.2.4 remove-preview deployedCerts 与
// site/unmanage 执行守卫 SITE_019 同一函数）：遍历 acme 证书行——命中返回
// {certId, primaryDomain} 清单。
func (s *Service) deployedCertsFor(ctx context.Context, grp []*SiteEntry) ([]CertRefItem, error) {
	rows, err := s.store.Cert().List(ctx)
	if err != nil {
		return nil, fmt.Errorf("site-mgmt: deployed certs list: %w", err)
	}
	sslPaths := map[string]bool{}
	siteIDs := map[string]bool{}
	for _, g := range grp {
		siteIDs[g.SiteID] = true
		if ref := strings.TrimSpace(g.Block.SSLCert); ref != "" {
			sslPaths[filepath.Clean(ref)] = true
		}
	}
	out := []CertRefItem{}
	for _, row := range rows {
		if row.Source != storesitemgmt.SourceAcme || row.StoragePath == nil {
			continue
		}
		hit := sslPaths[filepath.Clean(*row.StoragePath)]
		if !hit {
			for sid := range siteIDs {
				if _, ok := row.DeployPrevRefs[sid]; ok {
					hit = true
					break
				}
			}
		}
		if hit {
			out = append(out, CertRefItem{CertID: row.ID, PrimaryDomain: row.PrimaryDomain})
		}
	}
	return out, nil
}

// ---- GET /sites/site/remove-preview（§4.2.4）----

// RemovePreview 移除预检（删除与移出管理共用；admin；只读零副作用；nginx
// 不可用不影响——纯读，CheckTrashable 亦只读）。
func (s *Service) RemovePreview(ctx context.Context, siteID string) (*RemovePreviewData, error) {
	a, err := s.assessRemove(ctx, siteID, false)
	if err != nil {
		return nil, err
	}
	data := &RemovePreviewData{
		SiteID:        a.entry.SiteID,
		Origin:        a.origin.Origin,
		Legacy:        a.origin.Legacy,
		SiteType:      a.origin.SiteType,
		SourceFile:    a.entry.File,
		ServerNames:   nonEmpty(a.entry.Block.ServerNames),
		OtherSites:    a.otherSites,
		FileShared:    len(a.otherSites) > 0,
		DeployedCerts: a.deployed,
	}
	if data.Origin == SiteOriginPanel {
		data.Action = RemoveActionDelete
	} else {
		data.Action = RemoveActionUnmanage
	}
	data.UnmanageBlocked = len(a.deployed) > 0
	if a.root != "" {
		v := a.root
		data.Root = &v
	}
	tr := s.assessRootTrash(ctx, a)
	data.RootTrashable = tr.trashable
	if tr.reason != "" {
		v := tr.reason
		data.RootTrashableReason = &v
	}
	if tr.cause != "" {
		v := tr.cause
		data.RootTrashableCause = &v
	}
	if tr.message.Zh != "" {
		v := tr.message.For(i18n.FromContext(ctx))
		data.RootTrashableMessage = &v
	}
	return data, nil
}

// rootTrashVerdict 根目录处理评估结论（预检与执行同口径）。
type rootTrashVerdict struct {
	trashable bool
	reason    string    // SITE_018 data.reason
	cause     string    // 上游错误码或 site_mgmt
	message   i18n.Text // 面向用户的自然语言说明（双语）
}

// assessRootTrash 根目录业务守卫（本模块）+ 提供方结构性预检（只读）。业务
// 守卫不通过直接给结论；通过后调 CheckTrashable 并按 D-25 错误映射。
func (s *Service) assessRootTrash(ctx context.Context, a *removalAssess) rootTrashVerdict {
	if a.root == "" {
		return rootTrashVerdict{reason: RootReasonNoRoot,
			message: i18n.B("该站点没有声明网站根目录（反向代理站点常见），无需处理根目录",
				"This site does not declare a root directory (common for reverse proxy sites); no root handling is needed")}
	}
	// 聚合组内各块 root 去重后唯一（multiple_roots）。
	roots := map[string]bool{}
	for _, g := range a.group {
		if r := strings.TrimSpace(g.Block.Root); r != "" {
			roots[r] = true
		}
	}
	if len(roots) > 1 {
		return rootTrashVerdict{reason: RootReasonMultipleRoots,
			message: i18n.B("该站点的多个配置块声明了不同的根目录，不能一并移入回收站；请先统一根目录或只删配置",
				"Multiple configuration blocks of this site declare different root directories and cannot be moved to trash together; unify the roots first or delete only the configuration")}
	}
	// 共用目录守卫：其他站点（全量扫描为准，含已移出管理的站点）的 root 与
	// 该目录相同、位于其内或包含它 → 不可移入（shared_root）。
	if other, ok := sharedRootWith(a.scan, a.group, a.root); ok {
		return rootTrashVerdict{reason: RootReasonSharedRoot,
			message: i18n.B(
				"网站根目录被其他站点（如 "+other+"）共用，移入回收站会影响其运行；请只删除配置，目录到文件管理单独处理",
				"The site root is shared with other sites (e.g. "+other+"); moving it to trash would affect them; delete only the configuration and handle the directory separately in File Manager")}
	}
	// 面板自身目录守卫：PANEL_OWNED_DIRS 本身或其上级/下级（protected，
	// cause=site_mgmt；系统关键目录清单归 file-manager）。
	for _, owned := range PanelOwnedDirs(s.gw.ConfRoot(), s.dataDir) {
		e := filepath.Clean(owned)
		r := filepath.Clean(a.root)
		if r == e || isUnderPath(r, e) || isUnderPath(e, r) {
			return rootTrashVerdict{reason: RootReasonProtected, cause: RootCauseSiteMgmt,
				message: i18n.B("该目录是面板自身使用的目录，不能移入回收站",
					"This directory is used by the panel itself and cannot be moved to trash")}
		}
	}
	// 提供方结构性校验（CheckTrashable 只读零变更）。
	if s.trash == nil {
		// 防御：装配缺回收站通道时保护性拒绝（fail-closed；本模块无直接
		// 删除路径兜底，I-18）。
		return rootTrashVerdict{reason: RootReasonProtected, cause: RootCauseSiteMgmt,
			message: i18n.B("回收站通道不可用，网站根目录保持原位置；可只删除站点配置",
				"The trash channel is unavailable; the site root stays in place; you can delete only the site configuration")}
	}
	if err := s.trash.CheckTrashable(ctx, a.root); err != nil {
		return s.mapTrashCheckErr(err)
	}
	return rootTrashVerdict{trashable: true}
}

// mapTrashCheckErr CheckTrashable 错误 → SITE_018 data{reason, cause, message}
// （D-25 错误映射表；message 为面向用户的自然语言）。
func (s *Service) mapTrashCheckErr(err error) rootTrashVerdict {
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		return rootTrashVerdict{reason: RootReasonInvalidPath, cause: RootCauseSiteMgmt,
			message: i18n.B("网站根目录不满足移入回收站的条件，已保留在原位置",
				"The site root does not meet the requirements for moving to trash and was kept in place")}
	}
	switch ec.Symbol() {
	case "FILE_001":
		return rootTrashVerdict{reason: RootReasonInvalidPath, cause: ec.Symbol(),
			message: i18n.B("网站根目录路径形态非法，不能移入回收站",
				"The site root path is invalid and cannot be moved to trash")}
	case "FILE_003":
		// 根目录已不存在：预检禁用勾选项；执行期不报错（跳过并告知）。
		return rootTrashVerdict{reason: RootReasonNotExists, cause: ec.Symbol(),
			message: i18n.B("网站根目录已不存在，无需移入回收站",
				"The site root no longer exists; no need to move it to trash")}
	case "FILE_012":
		return rootTrashVerdict{reason: RootReasonNotDirectory, cause: ec.Symbol(),
			message: i18n.B("网站根目录路径不是一个目录，不能移入回收站",
				"The site root path is not a directory and cannot be moved to trash")}
	case "FILE_016":
		reason := trashReasonOf(ec)
		msg := i18n.B("网站根目录不满足移入回收站的条件，已保留在原位置",
			"The site root does not meet the requirements for moving to trash and was kept in place")
		switch reason {
		case fileman.ReasonSymlink:
			msg = i18n.B("网站根目录自身是符号链接，不能移入回收站",
				"The site root itself is a symbolic link and cannot be moved to trash")
		case fileman.ReasonMountPoint:
			msg = i18n.B("网站根目录是独立的挂载点，不能移入回收站",
				"The site root is a separate mount point and cannot be moved to trash")
		case fileman.ReasonCrossDev:
			msg = i18n.B("网站目录与回收站不在同一块磁盘上，无法移入回收站",
				"The site directory and the trash are not on the same disk; cannot move to trash")
		case fileman.ReasonProtected:
			msg = i18n.B("该目录是系统关键目录或面板使用的目录，不能移入回收站",
				"This directory is a critical system directory or used by the panel and cannot be moved to trash")
		}
		return rootTrashVerdict{reason: reason, cause: ec.Symbol(), message: msg}
	default:
		// FILE_013 等执行期失败不在预检映射面（执行期入 warnings）。
		return rootTrashVerdict{reason: RootReasonInvalidPath, cause: ec.Symbol(),
			message: i18n.B("网站根目录不满足移入回收站的条件，已保留在原位置",
				"The site root does not meet the requirements for moving to trash and was kept in place")}
	}
}

// trashReasonOf 提取 FILE_016 载荷中的 reason。
func trashReasonOf(ec *errcode.Error) string {
	if data, ok := ec.Data().(fileman.ReasonData); ok {
		return data.Reason
	}
	return fileman.ReasonProtected
}

// sharedRootWith 报告 root 是否被本聚合组之外的其他站点引用（相同 / 位于其内
// / 包含它均视为共用）；命中时返回对方主域名（提示文本用）。
func sharedRootWith(scan *ScanResult, grp []*SiteEntry, root string) (string, bool) {
	r := filepath.Clean(root)
	inGroup := map[string]bool{}
	for _, g := range grp {
		inGroup[g.SiteID] = true
	}
	for i := range scan.Entries {
		e := &scan.Entries[i]
		if inGroup[e.SiteID] {
			continue
		}
		other := strings.TrimSpace(e.Block.Root)
		if other == "" {
			continue
		}
		o := filepath.Clean(other)
		if o == r || isUnderPath(o, r) || isUnderPath(r, o) {
			name := ""
			if len(e.Block.ServerNames) > 0 {
				name = e.Block.ServerNames[0]
			} else {
				name = filepath.Base(e.File)
			}
			return name, true
		}
	}
	return "", false
}

// isUnderPath 报告 child 是否严格位于 parent 之内（不等值；路径分隔符经
// ToSlash 归一，Windows/Linux 判定一致）。
func isUnderPath(child, parent string) bool {
	c := filepath.ToSlash(filepath.Clean(child))
	p := filepath.ToSlash(filepath.Clean(parent))
	if !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return strings.HasPrefix(c, p) && c != filepath.ToSlash(filepath.Clean(parent))
}

// ---- POST /sites/site/delete（§4.2.4，D-25）----

// DeleteSite 删除面板创建站点：守卫链 → removePipeline → 清 deploy_prev_refs
// → reload → [trashRoot] TrashDirectory → 审计 site_deleted。失败语义（如实，
// 不包装成整体失败也不静默）：nginx -t 失败=自动恢复站点与根目录均未动
// （SITE_003）；reload 失败=配置已删除不回滚、根目录不处理（SITE_004 带
// data，rootTrashed=false）；移入回收站失败=站点删除成立 + warnings。
func (s *Service) DeleteSite(ctx context.Context, actor *authsvc.Identity, req SiteDeleteRequest) (*SiteDeleteData, error) {
	// v3.6：外部后端（Apache/Caddy）删除不经 nginx 可用性前置；nginx 维持
	// 既有 (0) I-12 顺序语义。
	if peek, perr := s.resolveSite(ctx, req.SiteID); perr != nil {
		if err := s.requireNginx(); err != nil {
			return nil, err
		}
		return nil, perr
	} else if webServerOf(peek) == WebServerNginx {
		if err := s.requireNginx(); err != nil { // (0) I-12
			return nil, err
		}
	}
	a, err := s.assessRemove(ctx, req.SiteID, false) // I-08 寻址（含在管视图过滤）
	if err != nil {
		return nil, err
	}
	// 来源守卫（D-24：面板创建 → 删除；错配 SITE_016）。
	if a.origin.Origin != SiteOriginPanel {
		return nil, errcode.ErrSiteOriginMismatch.WithData(OriginMismatchData{
			Origin: a.origin.Origin, Expected: SiteOriginPanel, Action: RemoveActionDelete})
	}
	// 文件独占守卫（SITE_017：整文件删除前提）。
	if len(a.otherSites) > 0 {
		return nil, errcode.ErrSiteFileShared.WithData(FileSharedData{OtherSites: a.otherSites})
	}
	// 根目录处理预检（trashRoot=true；业务守卫 + CheckTrashable）。
	warnings := []WarningItem{}
	trashRoot := req.TrashRoot && a.root != ""
	if req.TrashRoot {
		tr := s.assessRootTrash(ctx, a)
		switch {
		case tr.trashable:
			trashRoot = true
		case tr.reason == RootReasonNotExists:
			// 例外：根目录已不存在不拒绝——跳过处理并以告警告知。
			trashRoot = false
			warnings = append(warnings, WarningItem{Kind: WarnRootNotExists,
				Message: tr.message.For(i18n.FromContext(ctx))})
		default:
			return nil, errcode.ErrSiteRootNotTrashable.WithData(RootTrashData{
				Reason: tr.reason, Cause: tr.cause,
				Message: tr.message.For(i18n.FromContext(ctx))})
		}
	}
	blockIDs := make([]string, 0, len(a.group))
	for _, g := range a.group {
		blockIDs = append(blockIDs, g.SiteID)
	}
	data := &SiteDeleteData{
		SiteID:          a.entry.SiteID,
		SourceFile:      a.entry.File,
		DeletedBlockIDs: blockIDs,
		ReleasedCerts:   a.deployed,
		RootTrashed:     false,
		Warnings:        warnings,
	}
	if webServerOf(a.entry) != WebServerNginx {
		// v3.6 D-35 ⑨：Apache/Caddy 面板创建站点经适配器删除（备份 → 删除 →
		// 校验失败恢复 → 重启）。
		bak, out, reloaded, reloadErr2, derr := s.webServers.byType(webServerOf(a.entry)).deleteSite(ctx, a.entry)
		if derr != nil {
			return nil, derr
		}
		data.BackupFile = bak
		s.clearGroupDeployRefs(ctx, a.deployed, blockIDs, &warnings)
		data.Warnings = warnings
		if reloadErr2 != nil {
			data.Warnings = append(data.Warnings, WarningItem{Kind: WarnRootTrashSkipped,
				Message: i18n.T(ctx,
					"重启失败，网站根目录未移入回收站；手动重启成功后可在文件管理处理该目录",
					"Restart failed; the site root was not moved to trash; handle the directory in File Manager after a successful manual restart")})
			data.Output = out
			data.Reloaded = false
			s.auditAction(ctx, actor, AuditActionSiteDeleted, ObjectTypeSite, a.entry.SiteID,
				s.siteDeletedDetail(a, req.TrashRoot, false, nil, nil, "failed", data.ReleasedCerts, data.Warnings), true)
			return data, reloadErr2
		}
		data.Reloaded = reloaded
		if trashRoot {
			s.trashSiteRoot(ctx, actor, a, data)
		}
		var trashID *int64
		var trashPath *string
		if data.TrashID != nil {
			trashID = data.TrashID
		}
		if data.TrashOriginalPath != nil {
			trashPath = data.TrashOriginalPath
		}
		s.auditAction(ctx, actor, AuditActionSiteDeleted, ObjectTypeSite, a.entry.SiteID,
			s.siteDeletedDetail(a, req.TrashRoot, data.RootTrashed, trashID, trashPath, reloadState(data), data.ReleasedCerts, data.Warnings), true)
		return data, nil
	}
	// (1) removePipeline（删除形态；SITE_013/SITE_003〔已自动恢复〕/SITE_012）。
	backupFile, err := s.removePipeline(ctx, a.entry.File)
	if err != nil {
		return nil, err
	}
	data.BackupFile = backupFile
	// (2) 清除 deploy_prev_refs 中属于本站点各块的键（证书与证书文件保留；
	// 失败记 warnings 不阻断）。
	s.clearGroupDeployRefs(ctx, a.deployed, blockIDs, &warnings)
	data.Warnings = warnings
	// (3) reload（失败 → 跳过根目录处理，SITE_004 + data；配置已删除不回滚）。
	if rerr := s.reloadAfterWrite(ctx); rerr != nil {
		data.Warnings = append(data.Warnings, WarningItem{Kind: WarnRootTrashSkipped,
			Message: i18n.T(ctx,
				"重载失败，网站根目录未移入回收站（nginx 可能仍在服务该站点）；手动重载成功后可到文件管理处理该目录",
				"Reload failed; the site root was not moved to trash (nginx may still be serving this site); after a successful manual reload, handle the directory in File Manager")})
		out := reloadOutput(rerr)
		data.Output = out
		data.Reloaded = false
		s.auditAction(ctx, actor, AuditActionSiteDeleted, ObjectTypeSite, a.entry.SiteID,
			s.siteDeletedDetail(a, req.TrashRoot, false, nil, nil, "failed", data.ReleasedCerts, data.Warnings), true)
		return data, errcode.ErrReloadFailed.WithData(SiteErrorData{Output: out})
	}
	data.Reloaded = true
	// (4) trashRoot=true 且 reload 成功 → TrashIntake.TrashDirectory。
	if trashRoot {
		s.trashSiteRoot(ctx, actor, a, data)
	}
	// (5) 审计 site_deleted（配置删除事实成立即记，含重载成功路径）。
	var trashID *int64
	var trashPath *string
	if data.TrashID != nil {
		trashID = data.TrashID
	}
	if data.TrashOriginalPath != nil {
		trashPath = data.TrashOriginalPath
	}
	s.auditAction(ctx, actor, AuditActionSiteDeleted, ObjectTypeSite, a.entry.SiteID,
		s.siteDeletedDetail(a, req.TrashRoot, data.RootTrashed, trashID, trashPath, reloadState(data), data.ReleasedCerts, data.Warnings), true)
	// (6) 响应。
	return data, nil
}

// reloadState 审计 detail 的 reload 字段取值。
func reloadState(data *SiteDeleteData) string {
	if data.Reloaded {
		return "ok"
	}
	return "failed"
}

// reloadOutput 提取 reload 失败输出（SITE_004 data.output）。
func reloadOutput(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		if data, ok := ec.Data().(SiteErrorData); ok {
			return data.Output
		}
	}
	return ""
}

// trashSiteRoot 把站点根目录移入回收站（D-25 第 (4) 步）：DirPath=站点 root、
// Source=site_mgmt、SourceRef=主域名、Actor=发起删除的管理员。失败=站点删除
// 成立、目录留在原位，warnings += root_trash_failed（不回滚已删配置）。
func (s *Service) trashSiteRoot(ctx context.Context, actor *authsvc.Identity, a *removalAssess, data *SiteDeleteData) {
	ref := primaryOf(a.entry.Block.ServerNames)
	res, err := s.trash.TrashDirectory(ctx, fileman.TrashDirectoryRequest{
		DirPath:   a.root,
		Source:    fileman.TrashSourceSiteMgmt,
		SourceRef: ref,
		Actor:     actor,
	})
	if err != nil {
		slog.WarnContext(ctx, "site-mgmt: trash site root failed (site deletion stands)",
			"root", a.root, "site", a.entry.SiteID, "err", err)
		msg := i18n.T(ctx, "网站根目录移入回收站失败，目录仍在原位置：",
			"Failed to move the site root to trash; the directory remains in place: ") +
			trashFailMessage(ctx, err) +
			i18n.T(ctx, "；可到文件管理手动处理", "; you can handle it manually in File Manager")
		data.Warnings = append(data.Warnings, WarningItem{Kind: WarnRootTrashFailed, Message: msg})
		return
	}
	data.RootTrashed = true
	id := res.TrashID
	data.TrashID = &id
	p := res.OriginalPath
	data.TrashOriginalPath = &p
	size := res.Size
	data.TrashSize = &size
}

// trashFailMessage 移入回收站失败的原因提炼（人话；FILE_013 原样语义）。
func trashFailMessage(ctx context.Context, err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		switch ec.Symbol() {
		case "FILE_016":
			switch trashReasonOf(ec) {
			case fileman.ReasonCrossDev:
				return i18n.T(ctx, "网站目录与回收站不在同一块磁盘上",
					"The site directory and the trash are not on the same disk")
			case fileman.ReasonMountPoint:
				return i18n.T(ctx, "网站根目录是独立的挂载点",
					"The site root is a separate mount point")
			case fileman.ReasonSymlink:
				return i18n.T(ctx, "网站根目录自身是符号链接",
					"The site root itself is a symbolic link")
			}
			return i18n.T(ctx, "该目录是系统关键目录或面板使用的目录",
				"This directory is a critical system directory or used by the panel")
		case "FILE_003":
			return i18n.T(ctx, "网站根目录已不存在", "The site root no longer exists")
		}
	}
	return i18n.T(ctx, "文件系统操作失败", "File system operation failed")
}

// siteDeletedDetail 审计 detail（D-25/I-04：trashOriginalPath 为固定字段——
// 已移入时为入站真实路径，未移入时为 null）。
func (s *Service) siteDeletedDetail(a *removalAssess, trashRoot, rootTrashed bool,
	trashID *int64, trashOriginalPath *string, reload string, released []CertRefItem, warnings []WarningItem) map[string]any {
	d := map[string]any{
		"origin":            a.origin.Origin,
		"legacy":            a.origin.Legacy,
		"sourceFile":        a.entry.File,
		"blocks":            len(a.group),
		"trashRoot":         trashRoot,
		"rootTrashed":       rootTrashed,
		"trashOriginalPath": trashOriginalPath, // nil → JSON null（固定字段）
		"reload":            reload,
	}
	if trashID != nil {
		d["trashId"] = *trashID
	}
	if len(released) > 0 {
		d["releasedCerts"] = released
	}
	if len(warnings) > 0 {
		d["warnings"] = warnings
	}
	if ws := webServerOf(a.entry); ws != WebServerNginx {
		d["webServer"] = ws
	}
	return d
}

// clearGroupDeployRefs 清除该站点各块 siteId 的 deploy_prev_refs 键（I-05/
// D-25(2)：证书与证书文件保留；失败记 warnings 不阻断）。
func (s *Service) clearGroupDeployRefs(ctx context.Context, deployed []CertRefItem, blockIDs []string, warnings *[]WarningItem) {
	for _, c := range deployed {
		for _, sid := range blockIDs {
			if err := s.store.Cert().ClearDeployPrevRef(ctx, c.CertID, sid); err != nil {
				slog.WarnContext(ctx, "site-mgmt: clear deploy prev ref failed",
					"cert", c.CertID, "site", sid, "err", err)
				*warnings = append(*warnings, WarningItem{Kind: WarnCertRefClearFail,
					Message: i18n.T(ctx,
						"证书部署记录清理失败（证书已保留，可在证书页重新解除部署）",
						"Failed to clear the certificate deployment record (the certificate is preserved; you can undeploy it again on the Certificates page)")})
			}
		}
	}
}

// removePipeline WritePipeline 的删除形态（D-25：R-06 四步不变）——①写前
// 快照（失败 → SITE_013，配置未动）→ ②RemoveFile → ③TestConfig（通道不可用
// → 恢复快照 + SITE_012；ok=false → 恢复快照 + SITE_003，data.diff=被删内容
// 的全量 `-` 行）→ ④成功后 pruneBackups 并清除该文件备份桶内的 .origin-absent
// 标记。返回快照路径（审计与响应呈现）。
func (s *Service) removePipeline(ctx context.Context, file string) (string, error) {
	orig := ""
	exists := s.gw.Exists(file)
	if exists {
		b, _, err := s.gw.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("site-mgmt remove pipeline: read %s: %w", file, err)
		}
		orig = b
	}
	backupFile := ""
	if exists {
		bak, err := s.backupPathFor(file)
		if err != nil {
			return "", errcode.ErrSiteBackupFailed.WithData(ReasonData{Reason: err.Error()})
		}
		if err := s.gw.CopyFile(file, bak); err != nil {
			return "", errcode.ErrSiteBackupFailed.WithData(ReasonData{Reason: err.Error()})
		}
		backupFile = bak
	}
	if err := s.gw.RemoveFile(file); err != nil {
		return "", fmt.Errorf("site-mgmt remove pipeline: remove %s: %w", file, err)
	}
	tr, terr := s.gw.TestConfig(ctx)
	if terr != nil {
		if rerr := s.restoreRemoved(ctx, file, orig, exists); rerr != nil {
			slog.ErrorContext(ctx, "site-mgmt remove pipeline: restore after channel failure",
				"file", file, "err", rerr)
		}
		return "", errcode.ErrNginxUnavailable.WithData(ReasonData{Reason: terr.Error()})
	}
	if !tr.OK {
		// 被删内容的全量 `-` 行 diff（SITE_003）。
		diff := removedDiff(orig)
		if rerr := s.restoreRemoved(ctx, file, orig, exists); rerr != nil {
			slog.ErrorContext(ctx, "site-mgmt remove pipeline: restore after nginx -t failure",
				"file", file, "err", rerr)
		}
		return "", errcode.ErrNginxTestFailed.WithData(SiteErrorData{Diff: diff})
	}
	if exists {
		s.pruneBackups(ctx, file)
	}
	s.clearOriginAbsent(file)
	return backupFile, nil
}

// restoreRemoved 恢复被删文件（有原样=写回快照内容；无原样〔理论不可达：
// 删除必先存在〕=保持删除态如实记日志）。
func (s *Service) restoreRemoved(ctx context.Context, file, orig string, existed bool) error {
	if !existed {
		return nil
	}
	return s.gw.WriteFileAtomic(file, []byte(orig))
}

// removedDiff 被删除内容的全量 `-` 行 diff（SITE_003 data.diff，D-25）。
func removedDiff(orig string) string {
	lines := strings.Split(strings.TrimRight(orig, "\n"), "\n")
	var sb strings.Builder
	for _, ln := range lines {
		sb.WriteString("-")
		sb.WriteString(ln)
		sb.WriteString("\n")
	}
	return sb.String()
}

// clearOriginAbsent 清除备份桶内「原态=不存在」标记（D-25 ④：文件已随站点
// 删除，标记使命终结；失败静默——RemoveFile 对不存在路径幂等成功）。
func (s *Service) clearOriginAbsent(file string) {
	_ = s.gw.RemoveFile(filepath.Join(s.backupRoot, filepath.Base(file), originAbsentMarker))
}

// ---- POST /sites/site/unmanage · POST /sites/site/manage（§4.2.4，D-26）----

// UnmanageSite 移出管理（仅存量导入站点）：登记例外（INSERT OR IGNORE 幂等，
// 同一站点重复移出返回同一 exclusionId 且不重复记审计）→ 审计
// site_unmanaged（仅实际登记时记）。不触达 nginx（nginx 不可用亦可执行）、
// 不改文件、不 reload；统一判据守卫通过即无 deploy_prev_refs 键可清（D-26
// 的防御性清键随守卫失效——证书守卫已拦全部命中键）。
func (s *Service) UnmanageSite(ctx context.Context, actor *authsvc.Identity, siteID string) (*SiteUnmanageData, error) {
	a, err := s.assessRemove(ctx, siteID, true) // 幂等重复提交：寻址越过在管过滤
	if err != nil {
		return nil, err
	}
	if a.origin.Origin != SiteOriginExisting { // 来源守卫（SITE_016）
		return nil, errcode.ErrSiteOriginMismatch.WithData(OriginMismatchData{
			Origin: a.origin.Origin, Expected: SiteOriginExisting, Action: RemoveActionUnmanage})
	}
	if len(a.deployed) > 0 { // 证书守卫（统一判据 → SITE_019 data.certs[]）
		return nil, errcode.ErrSiteCertDeployed.WithData(CertDeployedData{Certs: a.deployed})
	}
	id, existed, err := s.store.Exclusion().InsertIgnore(ctx, storesitemgmt.SiteExclusion{
		SourceFile:  a.entry.File,
		ServerNames: serverNamesKey(a.entry.Block.ServerNames),
		CreatedAt:   s.clock(),
	})
	if err != nil {
		return nil, fmt.Errorf("site-mgmt: insert exclusion: %w", err)
	}
	if !existed {
		s.auditAction(ctx, actor, AuditActionSiteUnmanaged, ObjectTypeSite, a.entry.SiteID,
			map[string]any{"sourceFile": a.entry.File,
				"serverNames": nonEmpty(a.entry.Block.ServerNames)}, true)
	}
	return &SiteUnmanageData{
		SiteID:      a.entry.SiteID,
		SourceFile:  a.entry.File,
		ServerNames: nonEmpty(a.entry.Block.ServerNames),
		ExclusionID: id,
	}, nil
}

// ManageSite 重新纳入（D-26）：DELETE WHERE id=?；影响 0 行 → restored=false
// 幂等成功（记录已不存在即已是管理状态）。不触达 nginx。审计 site_managed
// 仅实际删除时记。
func (s *Service) ManageSite(ctx context.Context, actor *authsvc.Identity, req SiteManageRequest) (*SiteManageData, error) {
	affected, err := s.store.Exclusion().Delete(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("site-mgmt: delete exclusion: %w", err)
	}
	restored := affected > 0
	if restored {
		s.auditAction(ctx, actor, AuditActionSiteManaged, ObjectTypeSite, strconv.FormatInt(req.ID, 10),
			map[string]any{"id": req.ID}, true)
	}
	return &SiteManageData{ID: req.ID, Restored: restored}, nil
}
