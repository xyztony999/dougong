package quickdeploy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// siteUpstreamSyncGateway 是 site-mgmt 反代上游联动可选消费契约（adapter 实现）。
type siteUpstreamSyncGateway interface {
	UpdateReverseProxySiteUpstream(ctx context.Context, actor *authsvc.Identity, siteID string, hostPort int) error
}

// Update POST /app/deploy/update（v1.8 D-25，同步）：可改 hostPort / domain /
// https / memoryLimitMb / cpuLimit；编排参数重写（不整体重渲染）→ compose up
// 重建 → 域名变化同步站点 → 回写记录 → 审计。
func (q *QuickDeploy) Update(ctx context.Context, actor *authsvc.Identity, req UpdateAppRequest) (out *UpdateAppData, err error) {
	project := strings.TrimSpace(req.Project)
	rec, lerr := q.lookup(ctx, project)
	if lerr != nil {
		return nil, lerr
	}
	if oce := q.ensureNoInFlight(ctx, rec.Project); oce != nil {
		return nil, oce
	}
	if req.HostPort == nil && req.Domain == nil && req.HTTPS == nil &&
		req.MemoryLimitMB == nil && req.CPULimit == nil {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"values", "请至少修改一项配置", "At least one setting must be changed"))
	}
	if req.HostPort != nil && (*req.HostPort < 1 || *req.HostPort > 65535) {
		return nil, errReason(errcode.ErrQuickDeployHostPortInvalid,
			i18n.T(ctx, "宿主机端口须为 1~65535 的整数", "Host port must be an integer between 1 and 65535"))
	}
	if lerr := validateResourceLimits(CreateRequest{MemoryLimitMB: req.MemoryLimitMB, CPULimit: req.CPULimit}); lerr != nil {
		return nil, lerr
	}
	newHost := rec.HostPort
	if req.HostPort != nil {
		newHost = *req.HostPort
	}
	newDomain := rec.Domain
	if req.Domain != nil {
		newDomain = strings.TrimSpace(*req.Domain)
	}
	newHTTPS := rec.HTTPS
	if req.HTTPS != nil {
		newHTTPS = *req.HTTPS
	}
	newMem := rec.MemoryLimitMB
	if req.MemoryLimitMB != nil {
		newMem = *req.MemoryLimitMB
	}
	newCPU := rec.CPULimit
	if req.CPULimit != nil {
		newCPU = formatCPULimit(*req.CPULimit)
	}
	if newDomain != "" {
		if !validateDomain(newDomain) {
			return nil, errReason(errcode.ErrQuickDeployDomainInvalid, i18n.T(ctx,
				"域名格式不合法（仅小写字母、数字、点和连字符，不含协议/路径/端口/空格/通配符）",
				"Invalid domain format (use lowercase letters, digits, dots, and hyphens only; no scheme, path, port, spaces, or wildcard)"))
		}
	} else if newHTTPS {
		return nil, errReason(errcode.ErrQuickDeployDomainInvalid,
			i18n.T(ctx, "开启 HTTPS 时必须填写域名", "Domain is required when HTTPS is enabled"))
	}
	changed := make([]string, 0, 5)
	if newHost != rec.HostPort {
		changed = append(changed, "hostPort")
	}
	if newDomain != rec.Domain {
		changed = append(changed, "domain")
	}
	if newHTTPS != rec.HTTPS {
		changed = append(changed, "https")
	}
	if newMem != rec.MemoryLimitMB {
		changed = append(changed, "memoryLimitMb")
	}
	if newCPU != rec.CPULimit {
		changed = append(changed, "cpuLimit")
	}
	if len(changed) == 0 {
		var sid *string
		if rec.SiteID != "" {
			v := rec.SiteID
			sid = &v
		}
		return &UpdateAppData{Project: rec.Project, Changed: []string{},
			Warnings: []WarningItem{}, SiteID: sid, UpdatedAt: formatTS(rec.UpdatedAt)}, nil
	}
	defer func() {
		if err == nil {
			return
		}
		q.recordAudit(ctx, actor, AuditActionAppUpdated, rec.Project,
			map[string]any{"project": rec.Project, "changed": changed},
			audit.ResultFailure, symbolOf(err))
	}()

	// ① 编排参数重写（不整体重渲染）：校验首行面板标记 → 改写端口/资源行 → 原子写回。
	configPath := composeFilePath(rec.Directory)
	content, rerr := readPanelCompose(configPath)
	if rerr != nil {
		return nil, rerr
	}
	if req.HostPort != nil {
		content = rewriteHostPort(content, newHost)
	}
	if req.MemoryLimitMB != nil {
		content = setComposeResource(content, "mem_limit", fmt.Sprintf("%dm", newMem))
	}
	if req.CPULimit != nil {
		content = setComposeResource(content, "cpus", newCPU)
	}
	if werr := writeComposeAtomic(configPath, content); werr != nil {
		return nil, errReason(errcode.ErrQuickDeployAppUpdateFailed,
			i18n.T(ctx, "编排文件写入失败", "Failed to write the orchestration file")+": "+clipText(werr.Error(), 120))
	}

	// ② compose up 重建（数据卷保留；短暂中断）。
	if q.compose == nil {
		return nil, errReason(errcode.ErrQuickDeployAppUpdateFailed, "compose_unavailable")
	}
	fact := dockerx.ComposeProjectFact{
		Project: rec.Project, WorkingDir: rec.Directory, ConfigFile: configPath,
	}
	if uerr := q.compose.Run(ctx, fact, dockerx.VerbUp); uerr != nil {
		return nil, errReason(errcode.ErrQuickDeployAppUpdateFailed, updateFailureReason(ctx, uerr))
	}

	// ③ 域名 / HTTPS 变化同步站点（AutoSiteGateway 既有服务方法）。
	warnings := []WarningItem{}
	siteID := rec.SiteID
	effectiveHTTPS := newHTTPS
	switch {
	case rec.Domain == "" && newDomain != "":
		sid, serr := q.updateCreateSite(ctx, actor, newDomain, newHost)
		if serr != nil {
			return nil, serr
		}
		siteID = sid
		if newHTTPS {
			attached, warn := q.attachHTTPS(ctx, actor, siteID, newDomain)
			effectiveHTTPS = attached
			if warn != nil {
				warnings = append(warnings, *warn)
			}
		}
	case rec.Domain != "" && newDomain == "":
		if siteID != "" {
			if serr := q.updateDeleteSite(ctx, actor, siteID); serr != nil {
				return nil, serr
			}
		}
		siteID = ""
		effectiveHTTPS = false
	case rec.Domain != "" && newDomain != "" && newDomain != rec.Domain:
		if siteID == "" {
			sid, serr := q.updateCreateSite(ctx, actor, newDomain, newHost)
			if serr != nil {
				return nil, serr
			}
			siteID = sid
		} else if serr := q.updateSiteDomain(ctx, actor, siteID, newDomain, []string{"80"}); serr != nil {
			return nil, serr
		}
		if newHTTPS {
			attached, warn := q.attachHTTPS(ctx, actor, siteID, newDomain)
			effectiveHTTPS = attached
			if warn != nil {
				warnings = append(warnings, *warn)
			}
		} else {
			effectiveHTTPS = false
		}
	case rec.Domain != "" && newDomain == rec.Domain && newHTTPS != rec.HTTPS:
		if newHTTPS {
			if siteID == "" {
				sid, serr := q.updateCreateSite(ctx, actor, newDomain, newHost)
				if serr != nil {
					return nil, serr
				}
				siteID = sid
			}
			attached, warn := q.attachHTTPS(ctx, actor, siteID, newDomain)
			effectiveHTTPS = attached
			if warn != nil {
				warnings = append(warnings, *warn)
			}
		} else {
			if siteID != "" {
				if serr := q.updateSiteDomain(ctx, actor, siteID, newDomain, []string{"80"}); serr != nil {
					return nil, serr
				}
			}
			effectiveHTTPS = false
		}
	}

	// ③b 访问端口变化且存在自动站点：同步反代上游端口（可选网关能力）。
	if req.HostPort != nil && newHost != rec.HostPort && siteID != "" {
		if up, ok := q.site.(siteUpstreamSyncGateway); ok {
			if uerr := up.UpdateReverseProxySiteUpstream(ctx, actor, siteID, newHost); uerr != nil {
				return nil, errReason(errcode.ErrQuickDeploySiteLinkFailed, siteSyncReason(ctx, uerr))
			}
		}
	}

	// ④ 回写记录（updated_at / 可改字段 / site_id）。
	if q.store == nil {
		return nil, errors.New("quickdeploy: store unavailable")
	}
	if uerr := q.store.UpdateConfig(ctx, rec.Project, storequick.AppConfigUpdate{
		HostPort: newHost, Domain: newDomain, HTTPS: effectiveHTTPS, SiteID: siteID,
		MemoryLimitMB: newMem, CPULimit: newCPU,
	}); uerr != nil {
		return nil, fmt.Errorf("quickdeploy: update app record: %w", uerr)
	}

	// ⑤ 审计 quick_deploy_app_updated（detail={project, changed[]}，不含密码）。
	q.recordAudit(ctx, actor, AuditActionAppUpdated, rec.Project,
		map[string]any{"project": rec.Project, "changed": changed}, audit.ResultSuccess, "")

	var sidPtr *string
	if siteID != "" {
		v := siteID
		sidPtr = &v
	}
	if warnings == nil {
		warnings = []WarningItem{}
	}
	return &UpdateAppData{
		Project: rec.Project, Changed: changed, Warnings: warnings,
		SiteID: sidPtr, UpdatedAt: formatTS(q.now()),
	}, nil
}

func (q *QuickDeploy) updateCreateSite(ctx context.Context, actor *authsvc.Identity, domain string, hostPort int) (string, *errcode.Error) {
	if q.site == nil {
		return "", errReason(errcode.ErrQuickDeploySiteLinkFailed,
			i18n.T(ctx, "建站通道未装配", "Site integration is not configured"))
	}
	sid, err := q.site.CreateReverseProxySite(ctx, actor, SiteCreateParams{Domain: domain, HostPort: hostPort})
	if err != nil {
		return "", errReason(errcode.ErrQuickDeploySiteLinkFailed, siteSyncReason(ctx, err))
	}
	return sid, nil
}

func (q *QuickDeploy) updateSiteDomain(ctx context.Context, actor *authsvc.Identity, siteID, domain string, listen []string) *errcode.Error {
	if q.site == nil {
		return errReason(errcode.ErrQuickDeploySiteLinkFailed,
			i18n.T(ctx, "建站通道未装配", "Site integration is not configured"))
	}
	if err := q.site.UpdateSite(ctx, actor, SiteUpdateParams{SiteID: siteID, Domain: domain, Listen: listen}); err != nil {
		return errReason(errcode.ErrQuickDeploySiteLinkFailed, siteSyncReason(ctx, err))
	}
	return nil
}

func (q *QuickDeploy) updateDeleteSite(ctx context.Context, actor *authsvc.Identity, siteID string) *errcode.Error {
	if q.site == nil {
		return errReason(errcode.ErrQuickDeploySiteLinkFailed,
			i18n.T(ctx, "建站通道未装配", "Site integration is not configured"))
	}
	if err := q.site.DeleteSite(ctx, actor, siteID); err != nil && !isSiteNotFound(err) {
		return errReason(errcode.ErrQuickDeploySiteLinkFailed, siteSyncReason(ctx, err))
	}
	return nil
}

func siteSyncReason(ctx context.Context, err error) string {
	reason := clipErr(ctx, err)
	if reason == "" {
		reason = i18n.T(ctx, "站点同步失败", "Failed to synchronize the site")
	}
	return reason
}

// updateFailureReason 配置修改重建失败分类（QD_018 data.reason）。
func updateFailureReason(ctx context.Context, err error) string {
	if errors.Is(err, dockerx.ErrBusy) {
		return i18n.T(ctx, "这个项目正在执行别的 compose 操作，请稍后再试",
			"This project is running another compose operation; please try again later")
	}
	var ee *dockerx.ExecError
	if errors.As(err, &ee) {
		if strings.Contains(strings.ToLower(ee.Reason), "executable file not found") {
			return "compose_unavailable"
		}
		if r := clipText(firstLine(ee.Reason), 240); r != "" {
			return r
		}
	}
	if r := clipText(firstLine(err.Error()), 240); r != "" {
		return r
	}
	return i18n.T(ctx, "docker compose 没有成功", "docker compose did not succeed")
}

// readPanelCompose 读取并校验编排文件属面板生成（首行标记），否则 QD_018
// data.reason=compose_marker_missing。
func readPanelCompose(path string) (string, *errcode.Error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) || !isPanelComposeFile(path) {
			return "", errcode.ErrQuickDeployAppUpdateFailed.WithData(map[string]any{"reason": "compose_marker_missing"})
		}
		return "", errcode.ErrQuickDeployAppUpdateFailed.WithData(map[string]any{
			"reason": "compose_marker_missing"})
	}
	if !strings.HasPrefix(string(b), quickMarker) {
		return "", errcode.ErrQuickDeployAppUpdateFailed.WithData(map[string]any{"reason": "compose_marker_missing"})
	}
	return string(b), nil
}

// writeComposeAtomic 原子写编排文件（同目录临时文件 + rename；0600）。
func writeComposeAtomic(path, body string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".docker-compose-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.WriteString(body); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Chmod(path, 0o600)
}

var (
	portsLineRe    = regexp.MustCompile(`^(\s*-\s*)(["']?)([0-9]+):([0-9]+)(["']?)(\s*)$`)
	imageLineRe    = regexp.MustCompile(`^(\s*)image\s*:\s*.*$`)
	resourceLineRe = func(key string) *regexp.Regexp {
		return regexp.MustCompile(`^(\s*)` + regexp.QuoteMeta(key) + `\s*:.*$`)
	}
)

// rewriteHostPort 只改写端口映射行的宿主机侧（保留容器端口/引号/缩进）。
func rewriteHostPort(content string, newPort int) string {
	lines := strings.SplitAfter(content, "\n")
	portsIndent := -1
	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r\n")
		trimmed := strings.TrimSpace(line)
		if portsIndent < 0 {
			if trimmed == "ports:" {
				portsIndent = len(line) - len(strings.TrimLeft(line, " \t"))
			}
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if trimmed == "" {
			continue
		}
		if indent <= portsIndent {
			break
		}
		m := portsLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		replaced := m[1] + m[2] + strconv.Itoa(newPort) + ":" + m[4] + m[5] + m[6]
		lines[i] = replaced + raw[len(line):]
		break
	}
	return strings.Join(lines, "")
}

// setComposeResource 更新或删除 service 级资源限制行（mem_limit / cpus）；
// 不存在且新值非空时按 image 行缩进追加。
func setComposeResource(content, key, value string) string {
	re := resourceLineRe(key)
	rawLines := strings.SplitAfter(content, "\n")
	lines := make([]string, 0, len(rawLines)+1)
	replaced := false
	imageIndent := ""
	for _, raw := range rawLines {
		line := strings.TrimRight(raw, "\r\n")
		eol := raw[len(line):]
		if imageIndent == "" {
			if m := imageLineRe.FindStringSubmatch(line); m != nil {
				imageIndent = m[1]
			}
		}
		if m := re.FindStringSubmatch(line); m != nil && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			if !replaced {
				replaced = true
				if value == "" {
					continue // 删除行
				}
				lines = append(lines, m[1]+key+": "+strconv.Quote(value)+eol)
			}
			continue
		}
		lines = append(lines, raw)
	}
	if replaced || value == "" {
		return strings.Join(lines, "")
	}
	indent := imageIndent
	if indent == "" {
		indent = "    "
	}
	newLine := indent + key + ": " + strconv.Quote(value) + "\n"
	// 插到 image 行之后（无 image 行时追加到末尾）。
	out := make([]string, 0, len(lines)+1)
	inserted := false
	for _, raw := range lines {
		out = append(out, raw)
		if !inserted && imageLineRe.MatchString(strings.TrimRight(raw, "\r\n")) {
			out = append(out, newLine)
			inserted = true
		}
	}
	if !inserted {
		if len(out) > 0 && !strings.HasSuffix(out[len(out)-1], "\n") {
			out[len(out)-1] += "\n"
		}
		out = append(out, newLine)
	}
	return strings.Join(out, "")
}

// rewriteComposeImage 改写编排文件 image 行（升级用；保留 image 行缩进）。
func rewriteComposeImage(content, newImage string) (string, bool) {
	lines := strings.SplitAfter(content, "\n")
	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r\n")
		if m := imageLineRe.FindStringSubmatch(line); m != nil && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			lines[i] = m[1] + "image: " + newImage + raw[len(line):]
			return strings.Join(lines, ""), true
		}
	}
	return content, false
}
