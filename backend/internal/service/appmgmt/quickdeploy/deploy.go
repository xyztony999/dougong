// quickdeploy.go 是 v0.8 一键部署：面板自带两三个 compose 模板，编译进二进制，
// 不从网上拉清单，也不做应用商店。管理员选定模板、目录和宿主机端口后，
// 把编排写进该目录，再走既有 docker compose up 通道拉起。
// 模板不含 MySQL / Redis / MongoDB / PostgreSQL。
package quickdeploy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/internal/adapter/dockerx"
	"github.com/dougong/dougong/internal/errcode"
	"github.com/dougong/dougong/internal/i18n"
	"github.com/dougong/dougong/internal/service/audit"
	authsvc "github.com/dougong/dougong/internal/service/auth"
)

const quickMarker = "# dougong-quick-deploy\n"

// 目录名即 compose 项目名，与容器管理的项目名规则一致。
var quickProjectRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

var (
	errQuickUnknown = errcode.New("QD_001", "没有这个模板", "Template not found")
	errQuickDir     = errcode.New("QD_002", "目录不可用", "Directory unavailable")
	errQuickPort    = errcode.New("QD_003", "宿主机端口不合法", "Invalid host port")
	errQuickExists  = errcode.New("QD_004", "目录里已经有编排文件",
		"An orchestration file already exists in the directory")
	errQuickUp        = errcode.New("QD_005", "启动失败", "Failed to start")
	errQuickNoCompose = errcode.New("QD_006", "本机不能执行 docker compose",
		"docker compose cannot be executed on this host")
)

// ComposeUp 是既有 compose 通道（*dockerx.ComposeRunner 实现）。
type ComposeUp interface {
	Run(ctx context.Context, project dockerx.ComposeProjectFact, verb string) error
}

// ChangeAudit 是变更审计（*audit.Service 实现）。nil 时不记。
type ChangeAudit interface {
	Record(ctx context.Context, e audit.Entry) error
}

// QuickTemplate 是模板清单条目。镜像名只供展示，编排正文不从接口下发。
type QuickTemplate struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Summary       string `json:"summary"`
	Image         string `json:"image"`
	ContainerPort int    `json:"containerPort"`
}

// QuickTemplateList GET /deploy/templates。
type QuickTemplateList struct {
	Items []QuickTemplate `json:"items"`
}

// QuickDeployRequest POST /deploy/up。
type QuickDeployRequest struct {
	TemplateID string `json:"templateId"`
	Directory  string `json:"directory"`
	HostPort   int    `json:"hostPort"`
}

// QuickDeployResult 启动结果。不回传编排正文。
type QuickDeployResult struct {
	TemplateID  string `json:"templateId"`
	ProjectName string `json:"projectName"`
	Directory   string `json:"directory"`
	ConfigFile  string `json:"configFile"`
	HostPort    int    `json:"hostPort"`
	Started     bool   `json:"started"`
}

type quickTemplate struct {
	id            string
	name          string
	summary       string
	image         string
	containerPort int
	service       string
	command       []string
}

// builtinQuickTemplates 写死在二进制里。改清单只能发新版本。
var builtinQuickTemplates = []quickTemplate{
	{
		id: "whoami", name: "请求回显",
		summary:       "返回访问请求的来源信息，用来确认端口和反代是否通。",
		image:         "traefik/whoami:v1.10",
		containerPort: 80, service: "whoami",
	},
	{
		id: "nginx", name: "静态页面",
		summary:       "用 Nginx 提供默认静态页面。",
		image:         "nginx:1.27-alpine",
		containerPort: 80, service: "web",
	},
	{
		id: "echo", name: "文字回显",
		summary:       "访问时返回一段固定文字，用来检查容器是否起来。",
		image:         "hashicorp/http-echo:0.2.3",
		containerPort: 5678, service: "echo",
		command: []string{"-listen=:5678", "-text=你好，这是斗拱面板拉起的回显服务"},
	},
}

var foreignComposeNames = []string{"compose.yaml", "compose.yml", "docker-compose.yaml"}

// QuickDeploy 一键部署。
type QuickDeploy struct {
	compose ComposeUp
	audit   ChangeAudit
}

// NewQuickDeploy 构造。compose 为 nil 时启动会返回 QD_006。
func NewQuickDeploy(compose ComposeUp, audit ChangeAudit) *QuickDeploy {
	return &QuickDeploy{compose: compose, audit: audit}
}

// Templates 返回内置模板（顺序固定）。
func (q *QuickDeploy) Templates() QuickTemplateList {
	items := make([]QuickTemplate, 0, len(builtinQuickTemplates))
	for _, t := range builtinQuickTemplates {
		items = append(items, QuickTemplate{
			ID: t.id, Name: t.name, Summary: t.summary,
			Image: t.image, ContainerPort: t.containerPort,
		})
	}
	return QuickTemplateList{Items: items}
}

// Deploy 写入编排并 docker compose up -d。
func (q *QuickDeploy) Deploy(ctx context.Context, actor *authsvc.Identity, req QuickDeployRequest) (*QuickDeployResult, error) {
	def, ok := findQuickTemplate(req.TemplateID)
	if !ok {
		return nil, errQuickUnknown
	}
	if req.HostPort < 1 || req.HostPort > 65535 {
		return nil, errQuickPort
	}
	dir, project, err := cleanDeployDir(ctx, req.Directory)
	if err != nil {
		return nil, err
	}
	configPath := filepath.Join(dir, "docker-compose.yml")
	if err := ensureComposeWritable(ctx, dir, configPath); err != nil {
		return nil, err
	}
	body := renderQuickCompose(def, req.HostPort)
	if err := os.WriteFile(configPath, []byte(body), 0o644); err != nil {
		return nil, errQuickDir.WithData(map[string]any{"reason": i18n.T(ctx,
			"编排文件写不进去", "Cannot write the orchestration file")})
	}
	result := &QuickDeployResult{
		TemplateID: def.id, ProjectName: project, Directory: dir,
		ConfigFile: configPath, HostPort: req.HostPort,
	}
	if q.compose == nil {
		q.auditDeploy(ctx, actor, result, audit.ResultFailure, "QD_006")
		return nil, errQuickNoCompose
	}
	runErr := q.compose.Run(ctx, dockerx.ComposeProjectFact{
		Project: project, WorkingDir: dir, ConfigFile: configPath,
	}, dockerx.VerbUp)
	if runErr != nil {
		mapped := mapComposeUpError(ctx, runErr)
		symbol := "QD_005"
		var ec *errcode.Error
		if errors.As(mapped, &ec) {
			symbol = ec.Symbol()
		}
		q.auditDeploy(ctx, actor, result, audit.ResultFailure, symbol)
		return nil, mapped
	}
	result.Started = true
	q.auditDeploy(ctx, actor, result, audit.ResultSuccess, "")
	return result, nil
}

func findQuickTemplate(id string) (quickTemplate, bool) {
	for _, t := range builtinQuickTemplates {
		if t.id == id {
			return t, true
		}
	}
	return quickTemplate{}, false
}

func cleanDeployDir(ctx context.Context, raw string) (dir, project string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsRune(raw, 0) {
		return "", "", errQuickDir.WithData(map[string]any{
			"reason": i18n.T(ctx, "请填写目录", "Directory is required")})
	}
	dir = filepath.Clean(raw)
	if !filepath.IsAbs(dir) {
		return "", "", errQuickDir.WithData(map[string]any{
			"reason": i18n.T(ctx, "请填绝对路径", "Directory must be an absolute path")})
	}
	if isFilesystemRoot(dir) {
		return "", "", errQuickDir.WithData(map[string]any{
			"reason": i18n.T(ctx, "不能选磁盘根目录", "Cannot use a filesystem root directory")})
	}
	info, statErr := os.Stat(dir)
	if statErr != nil || !info.IsDir() {
		return "", "", errQuickDir.WithData(map[string]any{
			"reason": i18n.T(ctx, "目录不存在", "Directory does not exist")})
	}
	project = filepath.Base(dir)
	if !quickProjectRe.MatchString(project) {
		return "", "", errQuickDir.WithData(map[string]any{
			"reason": i18n.T(ctx,
				"目录名会作为项目名，只能用小写字母、数字和连字符，且不能以连字符开头",
				"Directory name is used as the project name; use only lowercase letters, digits, and hyphens, and do not start with a hyphen")})
	}
	return dir, project, nil
}

func isFilesystemRoot(dir string) bool {
	clean := filepath.Clean(dir)
	if clean == string(filepath.Separator) {
		return true
	}
	vol := filepath.VolumeName(clean)
	return vol != "" && clean == vol+string(filepath.Separator)
}

func ensureComposeWritable(ctx context.Context, dir, configPath string) error {
	for _, name := range foreignComposeNames {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return errQuickExists.WithData(map[string]any{
				"reason": i18n.T(ctx, "目录里已有 "+name, "Directory already contains "+name)})
		}
	}
	f, err := os.Open(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return errQuickDir.WithData(map[string]any{
			"reason": i18n.T(ctx, "无法读取已有编排文件", "Cannot read the existing orchestration file")})
	}
	defer f.Close()
	buf := make([]byte, len(quickMarker))
	n, readErr := io.ReadFull(f, buf)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		return errQuickDir.WithData(map[string]any{
			"reason": i18n.T(ctx, "无法读取已有编排文件", "Cannot read the existing orchestration file")})
	}
	if string(buf[:n]) != quickMarker {
		return errQuickExists.WithData(map[string]any{
			"reason": i18n.T(ctx,
				"目录里已有 docker-compose.yml，且不是面板写的",
				"Directory already contains docker-compose.yml that was not written by the panel")})
	}
	return nil
}

func renderQuickCompose(def quickTemplate, hostPort int) string {
	var b strings.Builder
	b.WriteString(quickMarker)
	fmt.Fprintf(&b, "# template=%s\n", def.id)
	b.WriteString("services:\n")
	fmt.Fprintf(&b, "  %s:\n", def.service)
	fmt.Fprintf(&b, "    image: %s\n", def.image)
	if len(def.command) > 0 {
		b.WriteString("    command:\n")
		for _, arg := range def.command {
			fmt.Fprintf(&b, "      - %s\n", strconv.Quote(arg))
		}
	}
	b.WriteString("    ports:\n")
	fmt.Fprintf(&b, "      - \"%d:%d\"\n", hostPort, def.containerPort)
	b.WriteString("    restart: unless-stopped\n")
	return b.String()
}

func mapComposeUpError(ctx context.Context, err error) error {
	if errors.Is(err, dockerx.ErrBusy) {
		return errQuickUp.WithData(map[string]any{
			"reason": i18n.T(ctx,
				"这个项目正在执行别的 compose 操作，请稍后再试",
				"This project is running another compose operation; please try again later")})
	}
	var ee *dockerx.ExecError
	if errors.As(err, &ee) {
		reason := clipText(ee.Reason, 240)
		if strings.Contains(ee.Reason, "executable file not found") {
			return errQuickNoCompose.WithData(map[string]any{"reason": reason})
		}
		if reason == "" {
			reason = i18n.T(ctx, "docker compose 没有成功", "docker compose did not succeed")
		}
		return errQuickUp.WithData(map[string]any{"reason": reason})
	}
	return errQuickUp.WithData(map[string]any{"reason": clipText(err.Error(), 240)})
}

func clipText(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	s = strings.ReplaceAll(s, "\r", " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "…"
}

func (q *QuickDeploy) auditDeploy(ctx context.Context, actor *authsvc.Identity, result *QuickDeployResult, outcome, symbol string) {
	if q.audit == nil || actor == nil || result == nil {
		return
	}
	detail := map[string]any{
		"templateId": result.TemplateID,
		"directory":  result.Directory,
		"hostPort":   result.HostPort,
		"project":    result.ProjectName,
	}
	if symbol != "" {
		detail["error"] = symbol
	}
	_ = q.audit.Record(ctx, audit.Entry{
		ActorName:  actor.Username,
		Category:   audit.CategoryChange,
		Action:     "quick_deploy",
		ObjectType: "compose_template",
		ObjectID:   result.TemplateID,
		Detail:     detail,
		Result:     outcome,
		Source:     audit.SourceWeb,
	})
}
