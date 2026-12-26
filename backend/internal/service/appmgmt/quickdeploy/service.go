// Package quickdeploy 是 app-mgmt 一键部署应用目录（api-app-mgmt.md v1.7）：
// 内置 8 个应用/框架模板随版本编译进二进制；管理员选模板填参数后一次完成
// 建库（复用已装 MySQL/MariaDB）、写编排（0600）、docker compose up、自动
// 建反代站与 HTTPS 复用、登记 quick_deploy_app 与审计；生命周期管理含启停
// 重启、日志尾部与移除（可选删数据）。
package quickdeploy

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// quickProjectRe 目录基名即 compose 项目名（api §B 校验规则）。
var quickProjectRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// domainRe 域名形态：小写字母/数字/点/连字符，无协议/路径/端口/空格/通配符；
// 长度 ≤253 另判。标签不以连字符开头/结尾、长度 1~63。
var domainRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*$`)

// ComposeRunner 是既有 docker compose 通道（*dockerx.ComposeRunner 实现）。
type ComposeRunner interface {
	Run(ctx context.Context, project dockerx.ComposeProjectFact, verb string) error
	ListProjectFacts(ctx context.Context) ([]dockerx.ComposeProjectFact, error)
	Logs(ctx context.Context, project dockerx.ComposeProjectFact, tail int) ([]string, error)
}

// ChangeAudit 是变更审计（*audit.Service 实现）。nil 时不记。
type ChangeAudit interface {
	Record(ctx context.Context, e audit.Entry) error
}

// AppStore 是 quick_deploy_app / deploy_template / deploy_app_task /
// deploy_app_backup 仓储契约（*storequick.Store 实现）。
type AppStore interface {
	Create(ctx context.Context, a storequick.App) (int64, error)
	GetByProject(ctx context.Context, project string) (storequick.App, error)
	List(ctx context.Context) ([]storequick.App, error)
	DeleteByProject(ctx context.Context, project string) error
	UpdateImage(ctx context.Context, project, image string) error
	UpdateConfig(ctx context.Context, project string, u storequick.AppConfigUpdate) error
	ListProjectsByTemplate(ctx context.Context, templateID string) ([]string, error)
	CreateTemplate(ctx context.Context, t storequick.Template) (int64, error)
	UpdateTemplate(ctx context.Context, t storequick.Template) error
	DeleteTemplate(ctx context.Context, slug string) error
	GetTemplateBySlug(ctx context.Context, slug string) (storequick.Template, error)
	ListTemplates(ctx context.Context) ([]storequick.Template, error)
	BeginTx(ctx context.Context) (*storequick.Tx, error)
	DeployTask() *storequick.DeployTaskRepo
	DeployBackup() *storequick.DeployBackupRepo
}

// QuickDeploy 一键部署应用目录。
type QuickDeploy struct {
	compose      ComposeRunner
	db           DatabaseProvisioner
	site         AutoSiteGateway
	store        AppStore
	audit        ChangeAudit
	panelDataDir string
	clock        func() time.Time
	rand         io.Reader
	wg           sync.WaitGroup
	taskPins     sync.Map // taskID → backupPin
	syncTasks    bool     // 测试注入：异步任务同步执行
}

// Option 是 QuickDeploy 构造选项。
type Option func(*QuickDeploy)

// WithPanelDataDir 注入面板数据目录（拒绝部署到该目录及其子目录 / 删除保护）。
func WithPanelDataDir(dir string) Option {
	return func(q *QuickDeploy) { q.panelDataDir = dir }
}

// WithClock 注入时钟（测试用）。
func WithClock(fn func() time.Time) Option {
	return func(q *QuickDeploy) {
		if fn != nil {
			q.clock = fn
		}
	}
}

// WithRandomReader 注入随机源（测试用；缺省 crypto/rand.Reader）。
func WithRandomReader(r io.Reader) Option {
	return func(q *QuickDeploy) {
		if r != nil {
			q.rand = r
		}
	}
}

// WithSyncTasks 让升级/备份任务同步执行（测试用；生产保持异步 goroutine）。
func WithSyncTasks() Option {
	return func(q *QuickDeploy) { q.syncTasks = true }
}

// WaitTasks 等待全部后台任务结束（main 优雅退出 / 测试用）。
func (q *QuickDeploy) WaitTasks() { q.wg.Wait() }

// NewQuickDeploy 构造实例。compose/db/site/store/audit 均可为 nil（对应能力
// 缺失时按错误码如实拒绝）；生产由 main 装配注入。
func NewQuickDeploy(compose ComposeRunner, db DatabaseProvisioner, site AutoSiteGateway,
	store AppStore, audit ChangeAudit, opts ...Option) *QuickDeploy {
	q := &QuickDeploy{
		compose: compose, db: db, site: site, store: store, audit: audit,
		clock: time.Now, rand: rand.Reader,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(q)
		}
	}
	if q.clock == nil {
		q.clock = time.Now
	}
	if q.rand == nil {
		q.rand = rand.Reader
	}
	return q
}

func (q *QuickDeploy) now() time.Time { return q.clock() }

func formatTS(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// projectFacts 读取 compose 项目实况；compose 未装配视为 daemon 不可用。
func (q *QuickDeploy) projectFacts(ctx context.Context) ([]dockerx.ComposeProjectFact, error) {
	if q.compose == nil {
		return nil, errors.New("quickdeploy: compose runner unavailable")
	}
	return q.compose.ListProjectFacts(ctx)
}

// List GET /app/deploy/apps：quick_deploy_app 清单 + 实时状态推导（不落库）。
func (q *QuickDeploy) List(ctx context.Context) (*AppListData, error) {
	now := q.now()
	out := &AppListData{Items: []DeployedAppItem{}, GeneratedAt: formatTS(now)}
	if q.store == nil {
		return out, nil
	}
	recs, err := q.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("quickdeploy: list apps: %w", err)
	}
	if len(recs) == 0 {
		return out, nil
	}
	facts, factsErr := q.projectFacts(ctx)
	byProject := make(map[string]*dockerx.ComposeProjectFact, len(facts))
	if factsErr == nil {
		for i := range facts {
			byProject[facts[i].Project] = &facts[i]
		}
	}
	// v1.8：在途任务归组（runningTaskId）与模板当前镜像（离线比对）。
	inFlight := map[string]int64{}
	if q.store != nil {
		if tasks, terr := q.store.DeployTask().ListInFlight(ctx); terr == nil {
			for _, t := range tasks {
				inFlight[t.Project] = t.ID
			}
		}
	}
	for _, rec := range recs {
		meta := itemMeta{
			templateName:  q.templateNameFor(ctx, rec.TemplateID),
			templateImage: q.templateImageFor(ctx, rec.TemplateID),
		}
		if id, ok := inFlight[rec.Project]; ok {
			v := id
			meta.runningTaskID = &v
		}
		out.Items = append(out.Items, q.buildItem(rec, byProject[rec.Project], factsErr, now, meta))
	}
	return out, nil
}

// itemMeta 是组装条目时的模板/任务附加信息（v1.8）。
type itemMeta struct {
	templateName  string
	templateImage string
	runningTaskID *int64
}

// buildItem 组装已部署应用条目并推导状态：
// daemon 不可用 → unavailable；无项目/目录/编排缺失 → missing；全 running →
// running；部分 running → partial；无 running（exited/created/paused 等）→ stopped。
func (q *QuickDeploy) buildItem(rec storequick.App, fact *dockerx.ComposeProjectFact,
	factsErr error, now time.Time, meta itemMeta) DeployedAppItem {
	if meta.templateName == "" {
		meta.templateName = templateName(rec.TemplateID)
	}
	item := DeployedAppItem{
		Project:          rec.Project,
		TemplateID:       rec.TemplateID,
		TemplateName:     meta.templateName,
		Directory:        rec.Directory,
		HostPort:         rec.HostPort,
		Domain:           rec.Domain,
		HTTPS:            rec.HTTPS,
		SiteID:           rec.SiteID,
		DBInstanceID:     rec.DBInstanceID,
		DBName:           rec.DBName,
		DBUser:           rec.DBUser,
		Status:           StatusUnavailable,
		AccessURL:        accessURL(rec.Domain, rec.HTTPS),
		CreatedBy:        rec.CreatedBy,
		CreatedAt:        formatTS(rec.CreatedAt),
		Image:            rec.Image,
		TemplateImage:    meta.templateImage,
		UpgradeAvailable: meta.templateImage != "" && meta.templateImage != rec.Image,
		RunningTaskID:    meta.runningTaskID,
	}
	if rec.MemoryLimitMB > 0 {
		v := rec.MemoryLimitMB
		item.MemoryLimitMb = &v
	}
	if rec.CPULimit != "" {
		v := rec.CPULimit
		item.CPULimit = &v
	}
	if factsErr != nil {
		return item
	}
	if fact == nil {
		item.Status = StatusMissing
		return item
	}
	total, running := 0, 0
	for _, c := range fact.Containers {
		total++
		if c.State == dockerx.StatusRunning {
			running++
		}
	}
	item.Containers = ContainerCount{Total: total, Running: running}
	if !installPresent(rec.Directory) || !fact.Locatable {
		item.Status = StatusMissing
		return item
	}
	switch {
	case total > 0 && running == total:
		item.Status = StatusRunning
	case running > 0:
		item.Status = StatusPartial
	default:
		item.Status = StatusStopped
	}
	return item
}

// accessURL：domain 非空时 http(s)://<domain>（https 按记录布尔），否则空串。
func accessURL(domain string, https bool) string {
	if domain == "" {
		return ""
	}
	if https {
		return "https://" + domain
	}
	return "http://" + domain
}

// installPresent 判断安装目录与编排文件是否仍在磁盘。
func installPresent(dir string) bool {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	info, err = os.Stat(composeFilePath(dir))
	if err != nil || info.IsDir() {
		return false
	}
	return true
}

func composeFilePath(dir string) string { return filepath.Join(dir, composeFileName) }

// Logs GET /app/deploy/logs：记录不存在 QD_007；项目不存在/未运行返回空 lines。
func (q *QuickDeploy) Logs(ctx context.Context, project string, tail int) (*LogsData, error) {
	project = strings.TrimSpace(project)
	if tail == 0 {
		tail = 500
	}
	if tail < 1 || tail > 2000 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"tail", "tail 须为 1~2000 的整数", "tail must be an integer between 1 and 2000"))
	}
	rec, err := q.lookup(ctx, project)
	if err != nil {
		return nil, err
	}
	if q.compose == nil {
		return nil, composeUnavailable(ctx,
			i18n.T(ctx, "本机不能执行 docker compose", "docker compose cannot be executed on this host"))
	}
	facts, err := q.compose.ListProjectFacts(ctx)
	if err != nil {
		return nil, composeUnavailable(ctx, clipText(err.Error(), 240))
	}
	var fact *dockerx.ComposeProjectFact
	for i := range facts {
		if facts[i].Project == rec.Project {
			fact = &facts[i]
			break
		}
	}
	empty := &LogsData{Lines: []string{}, GeneratedAt: formatTS(q.now())}
	if fact == nil || !fact.Locatable || !installPresent(rec.Directory) {
		return empty, nil
	}
	running := 0
	for _, c := range fact.Containers {
		if c.State == dockerx.StatusRunning {
			running++
		}
	}
	if running == 0 {
		return empty, nil
	}
	lines, err := q.compose.Logs(ctx, *fact, tail)
	if err != nil {
		return nil, composeUnavailable(ctx, clipText(err.Error(), 240))
	}
	if lines == nil {
		lines = []string{}
	}
	return &LogsData{Lines: lines, GeneratedAt: formatTS(q.now())}, nil
}

// lookup 按项目名读取登记记录；不存在 QD_007。
func (q *QuickDeploy) lookup(ctx context.Context, project string) (storequick.App, error) {
	if q.store == nil {
		return storequick.App{}, errcode.ErrQuickDeployAppNotFound
	}
	rec, err := q.store.GetByProject(ctx, project)
	if err != nil {
		if errors.Is(err, storequick.ErrNotFound) {
			return storequick.App{}, errcode.ErrQuickDeployAppNotFound
		}
		return storequick.App{}, fmt.Errorf("quickdeploy: load app %q: %w", project, err)
	}
	return rec, nil
}

// recordAudit 写审计（quick_deploy_app 对象；detail 不含任何密码）。
func (q *QuickDeploy) recordAudit(ctx context.Context, actor *authsvc.Identity,
	action, project string, detail map[string]any, result, symbol string) {
	q.recordAuditObj(ctx, actor, action, auditObjectType, project, detail, result, symbol)
}

// recordAuditObj 按指定对象类型写审计（模板对象 / 应用对象共用；detail 不含密码）。
func (q *QuickDeploy) recordAuditObj(ctx context.Context, actor *authsvc.Identity,
	action, objectType, objectID string, detail map[string]any, result, symbol string) {
	if q.audit == nil || actor == nil {
		return
	}
	if detail == nil {
		detail = map[string]any{}
	}
	if symbol != "" {
		detail["error"] = symbol
	}
	var actorID *int64
	if actor.UserID != 0 {
		id := actor.UserID
		actorID = &id
	}
	_ = q.audit.Record(ctx, audit.Entry{
		ActorID:    actorID,
		ActorName:  actor.Username,
		Category:   audit.CategoryChange,
		Action:     action,
		ObjectType: objectType,
		ObjectID:   objectID,
		Detail:     detail,
		Result:     result,
		Source:     audit.SourceWeb,
	})
}

// buildAuditEntry 构造审计条目（供事务内同写；与 recordAuditObj 同口径）。
func buildAuditEntry(actor *authsvc.Identity, action, objectType, objectID string,
	detail map[string]any, result string) audit.Entry {
	if detail == nil {
		detail = map[string]any{}
	}
	e := audit.Entry{
		Category: audit.CategoryChange, Action: action,
		ObjectType: objectType, ObjectID: objectID,
		Detail: detail, Result: result, Source: audit.SourceWeb,
	}
	if actor != nil {
		if actor.UserID != 0 {
			id := actor.UserID
			e.ActorID = &id
		}
		e.ActorName = actor.Username
	}
	return e
}

// inFlightTask 查询该应用的在做升级/备份任务（无则 nil）。
func (q *QuickDeploy) inFlightTask(ctx context.Context, project string) (*storequick.DeployTask, error) {
	if q.store == nil {
		return nil, nil
	}
	return q.store.DeployTask().InFlightByProject(ctx, project)
}

// ensureNoInFlight 在途任务互斥（QD_016 data={taskId, action}）。
func (q *QuickDeploy) ensureNoInFlight(ctx context.Context, project string) *errcode.Error {
	t, err := q.inFlightTask(ctx, project)
	if err != nil {
		return nil
	}
	if t != nil {
		return errcode.ErrQuickDeployAppTaskInFlight.WithData(map[string]any{
			"taskId": t.ID, "action": t.Action})
	}
	return nil
}

// symbolOf 提取错误码符号；非 errcode 错误归 INTERNAL（仅用于审计 detail）。
func symbolOf(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Symbol()
	}
	return "INTERNAL"
}

// localizedErrorText 上游错误转用户可读文本（errcode → "SYMBOL: 本地化消息"）。
func localizedErrorText(ctx context.Context, err error) string {
	if err == nil {
		return ""
	}
	var ec *errcode.Error
	if errors.As(err, &ec) {
		loc := ec.Localized(i18n.FromContext(ctx))
		return loc.Symbol() + ": " + loc.Message()
	}
	return err.Error()
}

// clipErr 截取上游错误文本（≤240 字符）作为 data.reason。
func clipErr(ctx context.Context, err error) string {
	if err == nil {
		return ""
	}
	var ee *dockerx.ExecError
	if errors.As(err, &ee) {
		return clipText(firstLine(ee.Reason), 240)
	}
	return clipText(localizedErrorText(ctx, err), 240)
}

// composeUnavailable 构造 QD_006（带 data.reason）。
func composeUnavailable(ctx context.Context, reason string) *errcode.Error {
	if strings.TrimSpace(reason) == "" {
		reason = i18n.T(ctx, "本机不能执行 docker compose", "docker compose cannot be executed on this host")
	}
	return errcode.ErrQuickDeployComposeUnavailable.WithData(map[string]any{"reason": reason})
}

// errReason 构造带 data.reason 的错误副本。
func errReason(base *errcode.Error, reason string) *errcode.Error {
	return base.WithData(map[string]any{"reason": reason})
}

// clipText 压缩空白（换行转空格）并截断到 max 个字符。
func clipText(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	s = strings.ReplaceAll(s, "\r", " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "…"
}

// firstLine 取文本首个非空行（compose 错误首行语义）。
func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}

// databaseSlug 生成库名/用户名：qd_ + 项目名小写字母数字下划线规整
// （连字符转下划线），总长 ≤32。
func databaseSlug(project string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(project) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		case r == '-':
			b.WriteRune('_')
		}
	}
	slug := "qd_" + b.String()
	if len(slug) > 32 {
		slug = slug[:32]
	}
	return slug
}

// passwordAlphabet 是随机密码字符集 [A-Za-z0-9]（62 字符）。
const (
	passwordAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	passwordLength   = 24
	// 256 - 256%62 = 248：拒绝采样上界，避免取模偏差。
	passwordRejectAbove = 248
)

// randomPassword 经 crypto/rand 生成 24 位 [A-Za-z0-9] 随机密码。
func (q *QuickDeploy) randomPassword() (string, error) {
	reader := q.rand
	if reader == nil {
		reader = rand.Reader
	}
	out := make([]byte, passwordLength)
	buf := make([]byte, 32)
	filled := 0
	for filled < len(out) {
		if _, err := io.ReadFull(reader, buf); err != nil {
			return "", fmt.Errorf("quickdeploy: read random bytes: %w", err)
		}
		for _, b := range buf {
			if int(b) >= passwordRejectAbove {
				continue
			}
			out[filled] = passwordAlphabet[int(b)%len(passwordAlphabet)]
			filled++
			if filled == len(out) {
				break
			}
		}
	}
	return string(out), nil
}

// validateDomain 校验域名形态（≤253、小写字母数字点连字符、无协议/路径/
// 端口/空格/通配符）。
func validateDomain(domain string) bool {
	if domain == "" || len(domain) > 253 {
		return false
	}
	if strings.ContainsAny(domain, " /:*?_") {
		return false
	}
	return domainRe.MatchString(domain)
}

// logWarn 记录回滚等非主因失败（slog.Warn，不改变返回的主错误）。
func logWarn(ctx context.Context, msg string, args ...any) {
	slog.WarnContext(ctx, "quickdeploy: "+msg, args...)
}

// replacePlaceholders 替换自定义模板白名单占位符（{{KEY}} 形态）。
func replacePlaceholders(content string, vals map[string]string) string {
	for k, v := range vals {
		content = strings.ReplaceAll(content, "{{"+k+"}}", v)
	}
	return content
}

// formatCPULimit 统一 CPU 上限字符串形态（最多两位小数、无多余零）。
func formatCPULimit(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	return s
}
