package quickdeploy

import (
	"context"
	"errors"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// 模板标识与字段形态（api-app-mgmt.md v1.8 D-23 / §3.4）。
var (
	templateSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
	imageRefRe     = regexp.MustCompile(`^(?:[a-zA-Z0-9][a-zA-Z0-9.-]*(?::[0-9]+)?/)?[a-z0-9]+(?:[._-][a-z0-9]+)*(?:/[a-z0-9]+(?:[._-][a-z0-9]+)*)*(?::[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?$`)
)

// 安全守卫规则名（v1.8 D-23 TEMPLATE_GUARD_RULES）。
const (
	GuardPrivileged      = "privileged"
	GuardDockerSocket    = "docker_socket"
	GuardPIDHost         = "pid_host"
	GuardNetworkModeHost = "network_mode_host"
	GuardSensitiveMount  = "sensitive_mount"
)

// guardHit 是安全守卫命中项（data.hits[]={rule, line}）。
type guardHit struct {
	Rule string `json:"rule"`
	Line int    `json:"line"`
}

// sensitiveMountPrefixes 绑定挂载宿主机敏感路径前缀（含面板数据目录）。
func (q *QuickDeploy) sensitiveMountPrefixes() []string {
	out := []string{"/etc", "/root", "/boot", "/proc", "/sys", "/dev", "/run", "/var/run"}
	if q.panelDataDir != "" {
		out = append([]string{path.Clean(q.panelDataDir)}, out...)
	}
	return out
}

// composeConfigChecker 是 ComposeRunner 的语法校验扩展方法（docker-mgmt 适配器提供）。
type composeConfigChecker interface {
	ConfigCheck(ctx context.Context, composeYAML string) (ok bool, output string, err error)
}

// validateTemplateRequest 形态校验（AUTH_012 / QD_014），返回规范化字段。
func (q *QuickDeploy) validateTemplateRequest(ctx context.Context, actor *authsvc.Identity,
	req TemplateRequest, update bool) (*storequick.Template, *errcode.Error) {
	var fields []errcode.FieldError
	slug := strings.TrimSpace(req.Slug)
	if !templateSlugRe.MatchString(slug) {
		fields = append(fields, errcode.Field("slug",
			"模板标识须为小写字母、数字和连字符，首字符非连字符，长度 1~32",
			"Template slug must use lowercase letters, digits, and hyphens, not start with a hyphen, and be 1-32 characters long"))
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		fields = append(fields, errcode.Field("name", "名称不能为空且不超过 64 个字符",
			"Name is required and must be at most 64 characters"))
	}
	if utf8.RuneCountInString(req.Description) > 2000 {
		fields = append(fields, errcode.Field("description", "描述不超过 2000 个字符",
			"Description must be at most 2000 characters"))
	}
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = categoryCustom
	}
	if !templateCategories[category] {
		fields = append(fields, errcode.Field("category",
			"分类须为 blog|cloud|code|knowledge|tools|custom",
			"Category must be blog|cloud|code|knowledge|tools|custom"))
	}
	if req.ContainerPort < 1 || req.ContainerPort > 65535 {
		fields = append(fields, errcode.Field("containerPort", "容器端口须为 1~65535 的整数",
			"Container port must be an integer between 1 and 65535"))
	}
	if req.DefaultHostPort < 1 || req.DefaultHostPort > 65535 {
		fields = append(fields, errcode.Field("defaultHostPort", "默认宿主机端口须为 1~65535 的整数",
			"Default host port must be an integer between 1 and 65535"))
	}
	dbEngine := strings.TrimSpace(req.DatabaseEngine)
	if req.RequiresDatabase {
		if dbEngine == "" {
			dbEngine = databaseEngineMySQL
		}
		if dbEngine != databaseEngineMySQL {
			fields = append(fields, errcode.Field("databaseEngine",
				"需要数据库时数据库引擎须为 mysql",
				"Database engine must be mysql when a database is required"))
		}
	} else if dbEngine != "" {
		fields = append(fields, errcode.Field("databaseEngine",
			"不需要数据库时数据库引擎须留空",
			"Database engine must be empty when no database is required"))
	}
	image := strings.TrimSpace(req.Image)
	if image != "" && (len(image) > 255 || !imageRefRe.MatchString(image)) {
		fields = append(fields, errcode.Field("image", "镜像格式不合法（名称[:tag]）",
			"Invalid image reference (name[:tag])"))
	}
	if strings.TrimSpace(req.ComposeContent) == "" {
		fields = append(fields, errcode.Field("composeContent", "编排内容不能为空",
			"Compose content is required"))
	} else if len(req.ComposeContent) > ComposeContentMaxBytes {
		fields = append(fields, errcode.Field("composeContent", "编排内容超过 64 KiB 上限",
			"Compose content exceeds the 64 KiB limit"))
	}
	if len(fields) > 0 {
		return nil, errcode.ErrValidation.WithFields(fields...)
	}
	if !update {
		if _, ok := findTemplate(slug); ok {
			return nil, errcode.ErrQuickDeployTemplateIDConflict.WithData(map[string]any{"slug": slug})
		}
		if q.store != nil {
			if _, err := q.store.GetTemplateBySlug(ctx, slug); err == nil {
				return nil, errcode.ErrQuickDeployTemplateIDConflict.WithData(map[string]any{"slug": slug})
			} else if !errors.Is(err, storequick.ErrTemplateNotFound) {
				return nil, errReason(errcode.ErrQuickDeployTemplateIDConflict, clipText(err.Error(), 120))
			}
		}
	}
	return &storequick.Template{
		Slug: slug, Name: name, Description: req.Description, Category: category,
		ContainerPort: req.ContainerPort, DefaultHostPort: req.DefaultHostPort,
		RequiresDatabase: req.RequiresDatabase, DatabaseEngine: dbEngine,
		Image: image, ComposeContent: req.ComposeContent, CreatedBy: actorName(actor),
	}, nil
}

// validateTemplateChain 保存校验链（顺序执行：语法 → 占位符 → 安全守卫；
// 统一 QD_013，data.reason 指明步骤）。
func (q *QuickDeploy) validateTemplateChain(ctx context.Context, compose string,
	requiresDatabase bool) *errcode.Error {
	// a. 语法：docker compose -f - config -q（标准输入零落盘）。
	if q.compose == nil {
		return errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{
			"reason": "docker_unavailable"})
	}
	checker, ok := q.compose.(composeConfigChecker)
	if !ok {
		return errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{
			"reason": "docker_unavailable"})
	}
	valid, output, err := checker.ConfigCheck(ctx, compose)
	if err != nil {
		return errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{
			"reason": "docker_unavailable"})
	}
	if !valid {
		detail := clipText(firstLine(output), 200)
		if detail == "" {
			detail = i18n.T(ctx, "docker compose 语法校验失败", "docker compose syntax validation failed")
		}
		return errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{
			"reason": "syntax", "detail": detail})
	}
	// b. 占位符：仅白名单 9 个；requiresDatabase=false 不得出现 DB 占位符。
	hits := checkPlaceholders(compose, requiresDatabase)
	if len(hits) > 0 {
		return errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{
			"reason": "placeholder", "hits": hits})
	}
	// c. 安全守卫。
	if guardHits := q.scanComposeGuards(compose); len(guardHits) > 0 {
		return errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{
			"reason": "guard", "hits": guardHits})
	}
	return nil
}

// checkPlaceholders 返回非法占位符清单（白名单外 {{…}} 或未声明数据库却使用
// DB 占位符；按出现顺序去重）。
func checkPlaceholders(content string, requiresDatabase bool) []string {
	dbSet := map[string]bool{}
	for _, n := range dbPlaceholders {
		dbSet[n] = true
	}
	seen := map[string]bool{}
	var hits []string
	for _, m := range placeholderRegexp.FindAllStringSubmatch(content, -1) {
		name := m[1]
		bad := !templatePlaceholders[name]
		if !bad && !requiresDatabase && dbSet[name] {
			bad = true
		}
		if bad {
			tok := m[0]
			if !seen[tok] {
				seen[tok] = true
				hits = append(hits, tok)
			}
		}
	}
	if hits == nil {
		hits = []string{}
	}
	return hits
}

var (
	privilegedRe      = regexp.MustCompile(`(?i)^\s*privileged\s*:\s*["']?(true|yes|on)["']?\s*(#.*)?$`)
	pidHostRe         = regexp.MustCompile(`(?i)^\s*pid\s*:\s*["']?host["']?\s*(#.*)?$`)
	networkModeHostRe = regexp.MustCompile(`(?i)^\s*network_mode\s*:\s*["']?host["']?\s*(#.*)?$`)
	listMountRe       = regexp.MustCompile(`^\s*-\s*["']?([^"'\s:]+):`)
	sourceMountRe     = regexp.MustCompile(`(?i)^\s*source\s*:\s*["']?([^"'\s#]+)["']?\s*(#.*)?$`)
)

// scanComposeGuards 安全守卫（D-23 拒绝清单：privileged / docker_socket /
// pid_host / network_mode_host / sensitive_mount）。
func (q *QuickDeploy) scanComposeGuards(content string) []guardHit {
	prefixes := q.sensitiveMountPrefixes()
	var hits []guardHit
	for i, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		lineNo := i + 1
		line := raw
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		switch {
		case privilegedRe.MatchString(line):
			hits = append(hits, guardHit{Rule: GuardPrivileged, Line: lineNo})
			continue
		case pidHostRe.MatchString(line):
			hits = append(hits, guardHit{Rule: GuardPIDHost, Line: lineNo})
			continue
		case networkModeHostRe.MatchString(line):
			hits = append(hits, guardHit{Rule: GuardNetworkModeHost, Line: lineNo})
			continue
		}
		if strings.Contains(line, "/var/run/docker.sock") || strings.Contains(line, "/run/docker.sock") {
			hits = append(hits, guardHit{Rule: GuardDockerSocket, Line: lineNo})
			continue
		}
		// 绑定挂载宿主机敏感路径：短语法列表项 `- /host:/container` 或长语法 source。
		var hostPath string
		if m := listMountRe.FindStringSubmatch(line); m != nil {
			hostPath = m[1]
		} else if m := sourceMountRe.FindStringSubmatch(line); m != nil {
			hostPath = m[1]
		}
		if hostPath != "" && isSensitiveHostPath(hostPath, prefixes) {
			hits = append(hits, guardHit{Rule: GuardSensitiveMount, Line: lineNo})
		}
	}
	return hits
}

func isSensitiveHostPath(p string, prefixes []string) bool {
	if !strings.HasPrefix(p, "/") {
		return false
	}
	clean := path.Clean(p)
	for _, pref := range prefixes {
		pref = path.Clean(pref)
		if pref == "" || pref == "." || pref == "/" {
			continue
		}
		if clean == pref || strings.HasPrefix(clean, pref+"/") {
			return true
		}
	}
	return false
}

// TemplateCreate POST /app/deploy/template-create。
func (q *QuickDeploy) TemplateCreate(ctx context.Context, actor *authsvc.Identity, req TemplateRequest) (*TemplateData, error) {
	tpl, ec := q.validateTemplateRequest(ctx, actor, req, false)
	if ec != nil {
		return nil, ec
	}
	if q.store == nil {
		return nil, errors.New("quickdeploy: store unavailable")
	}
	if ec := q.validateTemplateChain(ctx, tpl.ComposeContent, tpl.RequiresDatabase); ec != nil {
		return nil, ec
	}
	id, err := q.store.CreateTemplate(ctx, *tpl)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errcode.ErrQuickDeployTemplateIDConflict.WithData(map[string]any{"slug": tpl.Slug})
		}
		return nil, err
	}
	tpl.ID = id
	saved, gerr := q.store.GetTemplateBySlug(ctx, tpl.Slug)
	if gerr == nil {
		*tpl = saved
	}
	item := customTemplateItem(*tpl)
	q.recordAuditObj(ctx, actor, AuditActionTemplateCreated, auditObjectTypeTemplate,
		tpl.Slug, map[string]any{"slug": tpl.Slug, "name": tpl.Name}, audit.ResultSuccess, "")
	return &TemplateData{Template: item}, nil
}

// TemplateUpdate POST /app/deploy/template-update（slug 为寻址键、不可改）。
func (q *QuickDeploy) TemplateUpdate(ctx context.Context, actor *authsvc.Identity, req TemplateRequest) (*TemplateData, error) {
	slug := strings.TrimSpace(req.Slug)
	if !templateSlugRe.MatchString(slug) {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"slug", "模板标识须为小写字母、数字和连字符，首字符非连字符，长度 1~32",
			"Template slug must use lowercase letters, digits, and hyphens, not start with a hyphen, and be 1-32 characters long"))
	}
	if _, ok := findTemplate(slug); ok {
		return nil, errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{"reason": "builtin"})
	}
	if q.store == nil {
		return nil, errors.New("quickdeploy: store unavailable")
	}
	existing, err := q.store.GetTemplateBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, storequick.ErrTemplateNotFound) {
			return nil, errcode.ErrQuickDeployTemplateNotFound.WithData(map[string]any{"kind": "custom"})
		}
		return nil, err
	}
	tpl, ec := q.validateTemplateRequest(ctx, actor, req, true)
	if ec != nil {
		return nil, ec
	}
	if ec := q.validateTemplateChain(ctx, tpl.ComposeContent, tpl.RequiresDatabase); ec != nil {
		return nil, ec
	}
	tpl.ID = existing.ID
	tpl.CreatedBy = existing.CreatedBy
	if err := q.store.UpdateTemplate(ctx, *tpl); err != nil {
		if errors.Is(err, storequick.ErrTemplateNotFound) {
			return nil, errcode.ErrQuickDeployTemplateNotFound.WithData(map[string]any{"kind": "custom"})
		}
		return nil, err
	}
	saved, gerr := q.store.GetTemplateBySlug(ctx, slug)
	if gerr == nil {
		*tpl = saved
	}
	item := customTemplateItem(*tpl)
	q.recordAuditObj(ctx, actor, AuditActionTemplateUpdated, auditObjectTypeTemplate,
		tpl.Slug, map[string]any{"slug": tpl.Slug, "name": tpl.Name}, audit.ResultSuccess, "")
	return &TemplateData{Template: item}, nil
}

// TemplateDelete POST /app/deploy/template-delete：内置 → QD_013 reason=builtin；
// 被已部署应用引用 → QD_015 data.apps[]；否则删行 + 审计。
func (q *QuickDeploy) TemplateDelete(ctx context.Context, actor *authsvc.Identity, slug string) (*TemplateDeleteData, error) {
	slug = strings.TrimSpace(slug)
	if _, ok := findTemplate(slug); ok {
		return nil, errcode.ErrQuickDeployTemplateContentInvalid.WithData(map[string]any{"reason": "builtin"})
	}
	if q.store == nil {
		return nil, errors.New("quickdeploy: store unavailable")
	}
	existing, err := q.store.GetTemplateBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, storequick.ErrTemplateNotFound) {
			return nil, errcode.ErrQuickDeployTemplateNotFound.WithData(map[string]any{"kind": "custom"})
		}
		return nil, err
	}
	apps, err := q.store.ListProjectsByTemplate(ctx, slug)
	if err != nil {
		return nil, err
	}
	if len(apps) > 0 {
		return nil, errcode.ErrQuickDeployTemplateInUse.WithData(map[string]any{"apps": apps})
	}
	if err := q.store.DeleteTemplate(ctx, slug); err != nil {
		if errors.Is(err, storequick.ErrTemplateNotFound) {
			return nil, errcode.ErrQuickDeployTemplateNotFound.WithData(map[string]any{"kind": "custom"})
		}
		return nil, err
	}
	q.recordAuditObj(ctx, actor, AuditActionTemplateDeleted, auditObjectTypeTemplate,
		slug, map[string]any{"slug": slug, "name": existing.Name}, audit.ResultSuccess, "")
	return &TemplateDeleteData{Slug: slug, Deleted: true}, nil
}
