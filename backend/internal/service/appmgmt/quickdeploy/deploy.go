package quickdeploy

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// Create POST /app/deploy/create：校验链（顺序严格对齐 api-app-mgmt v1.7 §B）
// → 数据库配套 → 建目录/写编排(0600) → compose up → 自动建站/HTTPS 复用 →
// 登记 quick_deploy_app → 审计；任一步失败尽力回滚本次新建并记录 failure 审计。
func (q *QuickDeploy) Create(ctx context.Context, actor *authsvc.Identity, req CreateRequest) (out *CreateData, err error) {
	item, def, custom, terr := q.lookupTemplate(ctx, strings.TrimSpace(req.TemplateID))
	if terr != nil {
		return nil, terr
	}
	// v1.8：自定义模板部署前复验占位符（DB 占位符须模板声明需要数据库）。
	if custom != nil {
		if hits := checkPlaceholders(custom.ComposeContent, custom.RequiresDatabase); len(hits) > 0 {
			return nil, errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{
				"reason": "placeholder", "hits": hits})
		}
	}
	requiresDB := item.RequiresDatabase
	dir, dirExisted, derr := q.validateDeployDir(ctx, req.Directory)
	if derr != nil {
		return nil, derr
	}
	if req.HostPort < 1 || req.HostPort > 65535 {
		return nil, errReason(errcode.ErrQuickDeployHostPortInvalid,
			i18n.T(ctx, "宿主机端口须为 1~65535 的整数", "Host port must be an integer between 1 and 65535"))
	}
	project := filepath.Base(dir)
	if !quickProjectRe.MatchString(project) {
		return nil, errReason(errcode.ErrQuickDeployConflict, i18n.T(ctx,
			"目录名会作为项目名，只能用小写字母、数字和连字符，且不能以连字符开头",
			"Directory name is used as the project name; use only lowercase letters, digits, and hyphens, and do not start with a hyphen"))
	}
	hadConfig, cerr := q.checkProjectConflict(ctx, project, dir)
	if cerr != nil {
		return nil, cerr
	}
	domain := req.Domain
	if domain == "" {
		if req.HTTPS {
			return nil, errReason(errcode.ErrQuickDeployDomainInvalid,
				i18n.T(ctx, "开启 HTTPS 时必须填写域名", "Domain is required when HTTPS is enabled"))
		}
	} else if !validateDomain(domain) {
		return nil, errReason(errcode.ErrQuickDeployDomainInvalid, i18n.T(ctx,
			"域名格式不合法（仅小写字母、数字、点和连字符，不含协议/路径/端口/空格/通配符）",
			"Invalid domain format (use lowercase letters, digits, dots, and hyphens only; no scheme, path, port, spaces, or wildcard)"))
	}
	if lerr := validateResourceLimits(req); lerr != nil {
		return nil, lerr
	}
	var dbTarget DatabaseInstance
	var dbInstanceID int64
	if requiresDB {
		if req.DBInstanceID == nil || *req.DBInstanceID <= 0 {
			return nil, errReason(errcode.ErrQuickDeployDatabaseUnavailable,
				i18n.T(ctx, "请选择数据库实例", "Please select a database instance"))
		}
		dbInstanceID = *req.DBInstanceID
		if q.db == nil {
			return nil, errReason(errcode.ErrQuickDeployDatabaseUnavailable,
				i18n.T(ctx, "数据库管理模块不可用", "Database management is unavailable"))
		}
		target, verr := q.db.ValidateInstance(ctx, dbInstanceID)
		if verr != nil {
			reason := clipErr(ctx, verr)
			if reason == "" {
				reason = i18n.T(ctx, "数据库实例不可用", "Database instance is unavailable")
			}
			return nil, errReason(errcode.ErrQuickDeployDatabaseUnavailable, reason)
		}
		dbTarget = target
	}

	rb := &createRollback{
		q: q, actor: actor, dir: dir, configPath: composeFilePath(dir),
		hadConfig: hadConfig,
	}
	var (
		dbName, dbUser, dbPassword string
		dbCreds                    *DatabaseCredentials
		adminCreds                 *AdminCredentials
		adminPassword              string
		siteID                     string
		warnings                   = []WarningItem{}
		httpsAttached              bool
	)
	defer func() {
		if err == nil {
			return
		}
		rb.rollback(ctx)
		detail := createAuditDetail(item.ID, project, dir, req.HostPort, domain,
			httpsAttached, siteID, dbName, dbInstanceID, requiresDB)
		q.recordAudit(ctx, actor, AuditActionCreated, project, detail, audit.ResultFailure, symbolOf(err))
	}()

	// ① 数据库配套（复用已装 MySQL/MariaDB：建库 → 建用户 → 授权）。
	if requiresDB {
		dbName = databaseSlug(project)
		dbUser = dbName
		pw, rerr := q.randomPassword()
		if rerr != nil {
			return nil, fmt.Errorf("quickdeploy: generate database password: %w", rerr)
		}
		dbPassword = pw
		if perr := q.db.CreateDatabase(ctx, actor, dbInstanceID, dbName, "utf8mb4"); perr != nil {
			return nil, dbProvisionFailed(ctx, perr)
		}
		rb.dbInstanceID, rb.dbName, rb.dbUser, rb.dbCreated = dbInstanceID, dbName, dbUser, true
		if perr := q.db.CreateDBUser(ctx, actor, dbInstanceID, dbUser, "%", dbPassword); perr != nil {
			return nil, dbProvisionFailed(ctx, perr)
		}
		rb.dbUserCreated = true
		if perr := q.db.GrantDBUser(ctx, actor, dbInstanceID, dbUser, "%", dbName, "all"); perr != nil {
			return nil, dbProvisionFailed(ctx, perr)
		}
		dbCreds = &DatabaseCredentials{
			Host: "host.docker.internal", Port: dbTarget.Port,
			Name: dbName, User: dbUser, Password: dbPassword,
		}
	}
	// Nextcloud 管理员 admin + 随机密码（仅创建响应返回一次）；自定义模板
	// 在出现 {{ADMIN_PASSWORD}} 时生成并返回 credentials.admin。
	if def != nil && def.id == "nextcloud" {
		pw, rerr := q.randomPassword()
		if rerr != nil {
			return nil, fmt.Errorf("quickdeploy: generate admin password: %w", rerr)
		}
		adminPassword = pw
		adminCreds = &AdminCredentials{Username: "admin", Password: pw}
	} else if custom != nil && strings.Contains(custom.ComposeContent, "{{ADMIN_PASSWORD}}") {
		pw, rerr := q.randomPassword()
		if rerr != nil {
			return nil, fmt.Errorf("quickdeploy: generate admin password: %w", rerr)
		}
		adminPassword = pw
		adminCreds = &AdminCredentials{Username: "admin", Password: pw}
	}

	// ② 创建安装目录（MkdirAll 0755，记录本次新建）→ 写编排文件（0600）。
	if !dirExisted {
		if merr := os.MkdirAll(dir, 0o755); merr != nil {
			return nil, errReason(errcode.ErrQuickDeployDirInvalid,
				i18n.T(ctx, "无法创建安装目录", "Cannot create the installation directory")+": "+clipText(merr.Error(), 120))
		}
		rb.createdDir = true
	}
	var body string
	if custom != nil {
		replaced := replacePlaceholders(custom.ComposeContent, map[string]string{
			"PROJECT_NAME":   project,
			"HOST_PORT":      fmt.Sprintf("%d", req.HostPort),
			"INSTALL_DIR":    dir,
			"DB_HOST":        "host.docker.internal",
			"DB_PORT":        fmt.Sprintf("%d", dbTarget.Port),
			"DB_NAME":        dbName,
			"DB_USER":        dbUser,
			"DB_PASSWORD":    dbPassword,
			"ADMIN_PASSWORD": adminPassword,
		})
		body = quickMarker + "# template=" + item.ID + "\n" + replaced
		if !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
	} else {
		body = renderCompose(*def, composeParams{
			hostPort: req.HostPort, dbPort: dbTarget.Port,
			dbName: dbName, dbUser: dbUser, dbPassword: dbPassword,
			domain: domain, adminPassword: adminPassword,
			memoryLimitMB: req.MemoryLimitMB, cpuLimit: req.CPULimit,
		})
	}
	if werr := writeComposeFile(rb.configPath, body); werr != nil {
		if !hadConfig {
			_ = os.Remove(rb.configPath)
		}
		return nil, errReason(errcode.ErrQuickDeployDirInvalid,
			i18n.T(ctx, "编排文件写不进去", "Cannot write the orchestration file")+": "+clipText(werr.Error(), 120))
	}
	rb.wroteConfig = true

	// ③ docker compose up -d。
	if q.compose == nil {
		return nil, composeUnavailable(ctx,
			i18n.T(ctx, "本机不能执行 docker compose", "docker compose cannot be executed on this host"))
	}
	fact := dockerx.ComposeProjectFact{
		Project: project, WorkingDir: dir, ConfigFile: rb.configPath,
	}
	rb.composeFact = fact
	rb.composeUpAttempted = true
	if runErr := q.compose.Run(ctx, fact, dockerx.VerbUp); runErr != nil {
		return nil, mapComposeOpError(ctx, runErr)
	}

	// ④ 域名非空：自动建反向代理站；https=true 复用可用证书。
	if domain != "" {
		if q.site == nil {
			return nil, errReason(errcode.ErrQuickDeploySiteLinkFailed,
				i18n.T(ctx, "建站通道未装配", "Site integration is not configured"))
		}
		sid, serr := q.site.CreateReverseProxySite(ctx, actor, SiteCreateParams{
			Domain: domain, HostPort: req.HostPort,
		})
		if serr != nil {
			reason := clipErr(ctx, serr)
			if reason == "" {
				reason = i18n.T(ctx, "建站失败", "Failed to create the site")
			}
			return nil, errReason(errcode.ErrQuickDeploySiteLinkFailed, reason)
		}
		siteID = sid
		rb.siteID = siteID
		if req.HTTPS {
			attached, warning := q.attachHTTPS(ctx, actor, siteID, domain)
			httpsAttached = attached
			if warning != nil {
				warnings = append(warnings, *warning)
			}
		}
	}

	// ⑤ 插入 quick_deploy_app 记录。
	var recDBInstanceID *int64
	if requiresDB {
		v := dbInstanceID
		recDBInstanceID = &v
	}
	if q.store == nil {
		return nil, errors.New("quickdeploy: app store unavailable")
	}
	memLimit := 0
	if req.MemoryLimitMB != nil {
		memLimit = *req.MemoryLimitMB
	}
	cpuLimit := ""
	if req.CPULimit != nil {
		cpuLimit = formatCPULimit(*req.CPULimit)
	}
	rec := storequick.App{
		Project: project, TemplateID: item.ID, Directory: dir, HostPort: req.HostPort,
		Domain: domain, HTTPS: httpsAttached, SiteID: siteID,
		DBInstanceID: recDBInstanceID, DBName: dbName, DBUser: dbUser,
		CreatedBy: actorName(actor), Image: item.Image,
		MemoryLimitMB: memLimit, CPULimit: cpuLimit,
	}
	id, ierr := q.store.Create(ctx, rec)
	if ierr != nil {
		return nil, fmt.Errorf("quickdeploy: insert app record: %w", ierr)
	}
	rec.ID = id
	if saved, gerr := q.store.GetByProject(ctx, project); gerr == nil {
		rec = saved
	} else {
		now := q.now()
		rec.CreatedAt, rec.UpdatedAt = now, now
	}

	// ⑥ 审计 quick_deploy_app_created（detail 不含任何密码）。
	q.recordAudit(ctx, actor, AuditActionCreated, project,
		createAuditDetail(item.ID, project, dir, req.HostPort, domain,
			httpsAttached, siteID, dbName, dbInstanceID, requiresDB),
		audit.ResultSuccess, "")

	facts, factsErr := q.projectFacts(ctx)
	var factPtr *dockerx.ComposeProjectFact
	if factsErr == nil {
		for i := range facts {
			if facts[i].Project == rec.Project {
				factPtr = &facts[i]
				break
			}
		}
	}
	appItem := q.buildItem(rec, factPtr, factsErr, q.now(),
		itemMeta{templateName: item.Name, templateImage: item.Image})
	if warnings == nil {
		warnings = []WarningItem{}
	}
	return &CreateData{
		App:         appItem,
		Credentials: Credentials{Database: dbCreds, Admin: adminCreds},
		Warnings:    warnings,
	}, nil
}

func actorName(actor *authsvc.Identity) string {
	if actor == nil {
		return ""
	}
	return actor.Username
}

// createAuditDetail 构造创建审计 detail（字段固定，绝不含密码）。
func createAuditDetail(templateID, project, dir string, hostPort int, domain string,
	https bool, siteID, dbName string, dbInstanceID int64, hasDB bool) map[string]any {
	detail := map[string]any{
		"templateId": templateID,
		"project":    project,
		"directory":  dir,
		"hostPort":   hostPort,
		"domain":     domain,
		"https":      https,
		"siteId":     siteID,
		"dbName":     dbName,
	}
	if hasDB {
		detail["dbInstanceId"] = dbInstanceID
	}
	return detail
}

// validateDeployDir 校验安装目录（api §B QD_002）：非空、绝对路径、非根、
// 非面板数据目录及其子目录、存在时必须是目录；不存在返回 exists=false 由
// 执行阶段 MkdirAll 创建。
func (q *QuickDeploy) validateDeployDir(ctx context.Context, raw string) (string, bool, *errcode.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsRune(raw, 0) {
		return "", false, errReason(errcode.ErrQuickDeployDirInvalid,
			i18n.T(ctx, "请填写目录", "Directory is required"))
	}
	dir := filepath.Clean(raw)
	if !filepath.IsAbs(dir) {
		return "", false, errReason(errcode.ErrQuickDeployDirInvalid,
			i18n.T(ctx, "请填绝对路径", "Directory must be an absolute path"))
	}
	if isFilesystemRoot(dir) {
		return "", false, errReason(errcode.ErrQuickDeployDirInvalid,
			i18n.T(ctx, "不能选磁盘根目录", "Cannot use a filesystem root directory"))
	}
	if q.panelDataDir != "" && withinDir(q.panelDataDir, dir) {
		return "", false, errReason(errcode.ErrQuickDeployDirInvalid,
			i18n.T(ctx, "不能使用面板数据目录及其子目录", "Cannot use the panel data directory or its subdirectories"))
	}
	info, statErr := os.Stat(dir)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			return dir, false, nil
		}
		return "", false, errReason(errcode.ErrQuickDeployDirInvalid,
			i18n.T(ctx, "无法访问目录", "Cannot access the directory")+": "+clipText(statErr.Error(), 120))
	}
	if !info.IsDir() {
		return "", false, errReason(errcode.ErrQuickDeployDirInvalid,
			i18n.T(ctx, "路径已存在且不是目录", "Path already exists and is not a directory"))
	}
	return dir, true, nil
}

func isFilesystemRoot(dir string) bool {
	clean := filepath.Clean(dir)
	if clean == string(filepath.Separator) {
		return true
	}
	vol := filepath.VolumeName(clean)
	return vol != "" && clean == vol+string(filepath.Separator)
}

// withinDir 报告 child 是否等于 parent 或位于其子目录下。
func withinDir(parent, child string) bool {
	p := filepath.Clean(parent)
	c := filepath.Clean(child)
	rel, err := filepath.Rel(p, c)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// checkProjectConflict 校验项目名占用（记录/外来 compose/非面板 compose），
// 返回目录里是否已有面板写入的 docker-compose.yml（可覆盖）。
func (q *QuickDeploy) checkProjectConflict(ctx context.Context, project, dir string) (bool, *errcode.Error) {
	if q.store != nil {
		_, gerr := q.store.GetByProject(ctx, project)
		if gerr == nil {
			return false, errReason(errcode.ErrQuickDeployConflict,
				i18n.T(ctx, "已有同名部署记录", "A deployment with this project name already exists"))
		}
		if !errors.Is(gerr, storequick.ErrNotFound) {
			return false, errReason(errcode.ErrQuickDeployConflict,
				i18n.T(ctx, "无法检查项目占用", "Cannot check project conflicts")+": "+clipText(gerr.Error(), 120))
		}
	}
	for _, name := range foreignComposeNames {
		if _, serr := os.Stat(filepath.Join(dir, name)); serr == nil {
			return false, errReason(errcode.ErrQuickDeployConflict,
				i18n.T(ctx, "目录里已有 "+name, "Directory already contains "+name))
		}
	}
	configPath := composeFilePath(dir)
	info, serr := os.Stat(configPath)
	if serr != nil {
		if os.IsNotExist(serr) {
			return false, nil
		}
		return false, errReason(errcode.ErrQuickDeployConflict,
			i18n.T(ctx, "无法检查目录里的编排文件", "Cannot check orchestration files in the directory"))
	}
	if info.IsDir() || !isPanelComposeFile(configPath) {
		return false, errReason(errcode.ErrQuickDeployConflict,
			i18n.T(ctx, "目录里已有非面板写入的 docker-compose.yml",
				"Directory already contains a docker-compose.yml that was not written by the panel"))
	}
	return true, nil
}

// validateResourceLimits 校验可选资源限制（AUTH_012 fields）：
// memoryLimitMb 64~1048576 整数；cpuLimit 0.1~64 且最多两位小数。
func validateResourceLimits(req CreateRequest) *errcode.Error {
	var fields []errcode.FieldError
	if req.MemoryLimitMB != nil && (*req.MemoryLimitMB < 64 || *req.MemoryLimitMB > 1048576) {
		fields = append(fields, errcode.Field("memoryLimitMb",
			"内存限制须为 64~1048576 MB 的整数",
			"Memory limit must be an integer between 64 and 1048576 MB"))
	}
	if req.CPULimit != nil {
		v := *req.CPULimit
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0.1 || v > 64 ||
			math.Abs(v*100-math.Round(v*100)) > 1e-6 {
			fields = append(fields, errcode.Field("cpuLimit",
				"CPU 限制须为 0.1~64，最多两位小数",
				"CPU limit must be between 0.1 and 64 with at most two decimal places"))
		}
	}
	if len(fields) > 0 {
		return errcode.ErrValidation.WithFields(fields...)
	}
	return nil
}

func dbProvisionFailed(ctx context.Context, err error) *errcode.Error {
	reason := clipErr(ctx, err)
	if reason == "" {
		reason = i18n.T(ctx, "数据库操作失败", "Database operation failed")
	}
	return errReason(errcode.ErrQuickDeployDatabaseFailed, reason)
}

// mapComposeOpError 归一 compose 执行错误：ErrBusy/ExecError→QD_005（reason
// 取错误首行）；docker 可执行文件缺失→QD_006。
func mapComposeOpError(ctx context.Context, err error) *errcode.Error {
	if errors.Is(err, dockerx.ErrBusy) {
		return errReason(errcode.ErrQuickDeployComposeFailed, i18n.T(ctx,
			"这个项目正在执行别的 compose 操作，请稍后再试",
			"This project is running another compose operation; please try again later"))
	}
	var ee *dockerx.ExecError
	if errors.As(err, &ee) {
		reason := clipText(firstLine(ee.Reason), 240)
		if strings.Contains(strings.ToLower(ee.Reason), "executable file not found") {
			if reason == "" {
				reason = i18n.T(ctx, "本机不能执行 docker compose", "docker compose cannot be executed on this host")
			}
			return composeUnavailable(ctx, reason)
		}
		if reason == "" {
			reason = i18n.T(ctx, "docker compose 没有成功", "docker compose did not succeed")
		}
		return errReason(errcode.ErrQuickDeployComposeFailed, reason)
	}
	reason := clipText(firstLine(err.Error()), 240)
	if reason == "" {
		reason = i18n.T(ctx, "docker compose 没有成功", "docker compose did not succeed")
	}
	return errReason(errcode.ErrQuickDeployComposeFailed, reason)
}

// attachHTTPS 复用覆盖域名的 valid/expiring_soon 证书：UpdateSite 补 443 ssl
// 监听 + CertDeploy；无可用证书或附加失败只返回 warning（不使部署失败，保持
// HTTP）。成功返回 true。
func (q *QuickDeploy) attachHTTPS(ctx context.Context, actor *authsvc.Identity,
	siteID, domain string) (bool, *WarningItem) {
	noCert := &WarningItem{
		Kind: WarnHTTPSNoCertificate,
		Message: i18n.T(ctx,
			"无可用证书，保持 HTTP，可到 SSL 证书页申请",
			"No usable certificate found; staying on HTTP. You can request one on the SSL Certificates page"),
	}
	certs, err := q.site.CertList(ctx)
	if err != nil {
		logWarn(ctx, "cert list failed", "err", err)
		return false, noCert
	}
	cert, ok := findCoveringCert(certs, domain)
	if !ok {
		return false, noCert
	}
	attachFailed := &WarningItem{
		Kind:    WarnHTTPSAttachFailed,
		Message: i18n.T(ctx, "证书部署失败，保持 HTTP", "Failed to deploy the certificate; staying on HTTP"),
	}
	if err := q.site.UpdateSite(ctx, actor, SiteUpdateParams{
		SiteID: siteID, Domain: domain, Listen: []string{"80", "443 ssl"},
	}); err != nil {
		logWarn(ctx, "site update for https failed", "siteId", siteID, "err", err)
		return false, attachFailed
	}
	if err := q.site.CertDeploy(ctx, actor, cert.ID, siteID); err != nil {
		logWarn(ctx, "cert deploy failed", "siteId", siteID, "certId", cert.ID, "err", err)
		// 保持 HTTP：尽力把站点监听改回仅 80。
		if revertErr := q.site.UpdateSite(ctx, actor, SiteUpdateParams{
			SiteID: siteID, Domain: domain, Listen: []string{"80"},
		}); revertErr != nil {
			logWarn(ctx, "revert site listen after cert deploy failure", "siteId", siteID, "err", revertErr)
		}
		return false, attachFailed
	}
	return true, nil
}

// findCoveringCert 在证书列表中查找覆盖 domain 且状态 valid/expiring_soon
// 的证书（精确匹配或 *.父域 通配——通配仅覆盖单级子域）。
func findCoveringCert(certs []CertInfo, domain string) (CertInfo, bool) {
	domain = strings.ToLower(domain)
	for _, c := range certs {
		if c.Status != "valid" && c.Status != "expiring_soon" {
			continue
		}
		if certCovers(c, domain) {
			return c, true
		}
	}
	return CertInfo{}, false
}

func certCovers(c CertInfo, domain string) bool {
	names := make([]string, 0, len(c.Domains)+1)
	if c.PrimaryDomain != "" {
		names = append(names, c.PrimaryDomain)
	}
	names = append(names, c.Domains...)
	for _, n := range names {
		n = strings.ToLower(strings.TrimSpace(n))
		if n == "" {
			continue
		}
		if n == domain {
			return true
		}
		if strings.HasPrefix(n, "*.") {
			suffix := n[1:] // ".example.com"
			if strings.HasSuffix(domain, suffix) {
				prefix := strings.TrimSuffix(domain, suffix)
				if prefix != "" && !strings.Contains(prefix, ".") {
					return true
				}
			}
		}
	}
	return false
}

// createRollback 记录本次创建的资源，失败时反向清理（清理失败只记 slog.Warn）。
type createRollback struct {
	q                  *QuickDeploy
	actor              *authsvc.Identity
	dir                string
	configPath         string
	hadConfig          bool
	createdDir         bool
	wroteConfig        bool
	composeFact        dockerx.ComposeProjectFact
	composeUpAttempted bool
	siteID             string
	dbInstanceID       int64
	dbName             string
	dbUser             string
	dbCreated          bool
	dbUserCreated      bool
}

func (rb *createRollback) rollback(ctx context.Context) {
	rctx := context.WithoutCancel(ctx)
	if rb.composeUpAttempted && rb.q.compose != nil {
		if err := rb.q.compose.Run(rctx, rb.composeFact, dockerx.VerbDown); err != nil {
			logWarn(ctx, "rollback compose down failed",
				"project", rb.composeFact.Project, "err", err)
		}
	}
	if rb.siteID != "" && rb.q.site != nil {
		if err := rb.q.site.DeleteSite(rctx, rb.actor, rb.siteID); err != nil {
			logWarn(ctx, "rollback site delete failed", "siteId", rb.siteID, "err", err)
		}
	}
	if rb.dbUserCreated && rb.q.db != nil {
		if err := rb.q.db.DeleteDBUser(rctx, rb.actor, rb.dbInstanceID, rb.dbUser, "%"); err != nil {
			logWarn(ctx, "rollback db user delete failed", "user", rb.dbUser, "err", err)
		}
	}
	if rb.dbCreated && rb.q.db != nil {
		if err := rb.q.db.DeleteDatabase(rctx, rb.actor, rb.dbInstanceID, rb.dbName); err != nil {
			logWarn(ctx, "rollback database delete failed", "db", rb.dbName, "err", err)
		}
	}
	if rb.wroteConfig {
		if err := os.Remove(rb.configPath); err != nil && !os.IsNotExist(err) {
			logWarn(ctx, "rollback compose file remove failed", "file", rb.configPath, "err", err)
		}
	}
	if rb.createdDir {
		if err := os.RemoveAll(rb.dir); err != nil {
			logWarn(ctx, "rollback directory remove failed", "dir", rb.dir, "err", err)
		}
	}
}
