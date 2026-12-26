package serversecurity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storesec "github.com/dougong/dougong/backend/internal/store/serversecurity"
)

// Service 是 server-security 模块应用服务门面（41 接口业务承载 + 启动恢复 +
// 异步任务 worker）。handler 薄壳；所有业务逻辑在此层。
type Service struct {
	store          *storesec.Store
	audit          AuditRecorder
	sysd           SysdGateway
	journal        JournalGateway
	firewall       FirewallAllowanceGateway
	pkg            SystemPackageGateway
	runner         ExecRunner
	fs             FileSystem
	listeners      ListenPortSource
	panelPort      uint16
	dataDir        string
	clock          func() time.Time
	platform       Platform
	backupKeep     int
	installTimeout time.Duration
	cmdTimeout     time.Duration
	scanTimeout    time.Duration
	scanItemTO     time.Duration
	spawn          func(func())

	locksMu sync.Mutex
	locks   map[string]*sync.Mutex
}

// Options 是服务构造选项（依赖注入面；nil 依赖回落默认实现或未装配）。
type Options struct {
	Audit           AuditRecorder
	Sysd            SysdGateway
	Journal         JournalGateway
	Firewall        FirewallAllowanceGateway
	Packages        SystemPackageGateway
	Runner          ExecRunner
	FS              FileSystem
	FSRoot          string // 仅当 FS 为空时用于构造 OSFS（测试隔离根）
	Listeners       ListenPortSource
	PanelPort       uint16
	DataDir         string
	Clock           func() time.Time
	Platform        *Platform
	BackupKeep      int
	InstallTimeout  time.Duration
	CommandTimeout  time.Duration
	ScanTimeout     time.Duration
	ScanItemTimeout time.Duration
	Spawn           func(func())
}

// New 构造服务。
func New(store *storesec.Store, opts Options) *Service {
	s := &Service{
		store:          store,
		audit:          opts.Audit,
		sysd:           opts.Sysd,
		journal:        opts.Journal,
		firewall:       opts.Firewall,
		pkg:            opts.Packages,
		runner:         opts.Runner,
		fs:             opts.FS,
		listeners:      opts.Listeners,
		panelPort:      opts.PanelPort,
		dataDir:        opts.DataDir,
		clock:          opts.Clock,
		platform:       DefaultPlatform(),
		backupKeep:     opts.BackupKeep,
		installTimeout: opts.InstallTimeout,
		cmdTimeout:     opts.CommandTimeout,
		scanTimeout:    opts.ScanTimeout,
		scanItemTO:     opts.ScanItemTimeout,
		spawn:          opts.Spawn,
		locks:          make(map[string]*sync.Mutex),
	}
	if s.clock == nil {
		s.clock = time.Now
	}
	if s.runner == nil {
		s.runner = OSRunner{}
	}
	if s.fs == nil {
		s.fs = NewOSFS(opts.FSRoot)
	}
	if opts.Platform != nil {
		s.platform = *opts.Platform
	}
	if s.backupKeep <= 0 {
		s.backupKeep = BackupKeep
	}
	if s.installTimeout <= 0 {
		s.installTimeout = InstallTimeout
	}
	if s.cmdTimeout <= 0 {
		s.cmdTimeout = CmdTimeout
	}
	if s.scanTimeout <= 0 {
		s.scanTimeout = ScanTotalTimeout
	}
	if s.scanItemTO <= 0 {
		s.scanItemTO = ScanItemTimeout
	}
	return s
}

// SetSpawn 注入任务派发函数（测试同步执行；nil 回落 goroutine）。
func (s *Service) SetSpawn(fn func(func())) { s.spawn = fn }

// now 输出 RFC3339 UTC 时间戳（api-server-security.md §3.1 时间格式）。
func (s *Service) now() string { return s.clock().UTC().Format(time.RFC3339) }

// formatTimePtr 格式化可空时间为 RFC3339 UTC 字符串指针。
func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	v := t.UTC().Format(time.RFC3339)
	return &v
}

// formatTimePtrValue 格式化时间值指针。
func formatTimePtrValue(t time.Time) *string {
	v := t.UTC().Format(time.RFC3339)
	return &v
}

// checkPlatform 平台支持前置（非 Linux / 无 systemd → SEC_002）。
func (s *Service) checkPlatform() error {
	if s.platform.Supported {
		return nil
	}
	reason := s.platform.Reason
	if reason == "" {
		reason = "unsupported_platform"
	}
	return errcode.ErrSecUnsupportedPlatform.WithData(map[string]any{"reason": reason})
}

// lockScope 获取写作用域互斥锁（非阻塞：占用中 → SEC_003 data.scope）；
// 返回释放函数。
func (s *Service) lockScope(scope string) (func(), error) {
	s.locksMu.Lock()
	mu := s.locks[scope]
	if mu == nil {
		mu = &sync.Mutex{}
		s.locks[scope] = mu
	}
	s.locksMu.Unlock()
	if !mu.TryLock() {
		return nil, errcode.ErrSecOperationInProgress.WithData(map[string]any{"scope": scope})
	}
	return mu.Unlock, nil
}

// lockScopes 按固定顺序获取多个作用域锁（巡检修复用；部分获取失败时释放
// 已获取的锁并返回 SEC_003）。
func (s *Service) lockScopes(scopes []string) (func(), error) {
	uniq := make([]string, 0, len(scopes))
	seen := make(map[string]bool, len(scopes))
	for _, sc := range scopes {
		if sc == "" || seen[sc] {
			continue
		}
		seen[sc] = true
		uniq = append(uniq, sc)
	}
	sort.Strings(uniq)
	releases := make([]func(), 0, len(uniq))
	for _, sc := range uniq {
		rel, err := s.lockScope(sc)
		if err != nil {
			for i := len(releases) - 1; i >= 0; i-- {
				releases[i]()
			}
			return nil, err
		}
		releases = append(releases, rel)
	}
	return func() {
		for i := len(releases) - 1; i >= 0; i-- {
			releases[i]()
		}
	}, nil
}

// actorName 取审计操作者名（缺失回落 system）。
func actorName(actor *authsvc.Identity) string {
	if actor != nil && strings.TrimSpace(actor.Username) != "" {
		return actor.Username
	}
	return "system"
}

// actorID 取审计操作者 ID（缺失/非正数回落 nil）。
func actorID(actor *authsvc.Identity) *int64 {
	if actor == nil || actor.UserID <= 0 {
		return nil
	}
	id := actor.UserID
	return &id
}

// auditEntryOf 构造变更类审计载荷（source=web，category=change）。
func auditEntryOf(actor *authsvc.Identity, actorFallback, action, objectType, objectID string, detail any, result string) audit.Entry {
	name := actorName(actor)
	if name == "system" && actorFallback != "" {
		name = actorFallback
	}
	return audit.Entry{
		ActorID: actorID(actor), ActorName: name, Category: audit.CategoryChange,
		Action: action, ObjectType: objectType, ObjectID: objectID, Detail: detail,
		Result: result, Source: audit.SourceWeb,
	}
}

// recordAudit 记录一条变更审计（失败重试一次，仍失败只记日志不改变操作结果）。
func (s *Service) recordAudit(ctx context.Context, actor *authsvc.Identity, action, objectType, objectID string, detail any, result string) {
	if s.audit == nil {
		slog.WarnContext(ctx, "security: audit recorder not wired", "action", action)
		return
	}
	e := auditEntryOf(actor, "", action, objectType, objectID, detail, result)
	if err := s.audit.Record(ctx, e); err != nil {
		if err2 := s.audit.Record(ctx, e); err2 != nil {
			slog.ErrorContext(ctx, "security: audit record failed", "action", action, "objectId", objectID, "err", err2)
		}
	}
}

// secValidationData 是 SEC_001 data 载荷（fields 逐字段错误 + 可选 reason 原因码）。
type secValidationData struct {
	Fields []errcode.FieldError `json:"fields"`
	Reason string               `json:"reason,omitempty"`
}

// Localize 实现 i18n.Localizable：逐字段按语言选字。
func (d secValidationData) Localize(lang string) any {
	fields := make([]errcode.FieldError, 0, len(d.Fields))
	for _, f := range d.Fields {
		fields = append(fields, f.Localized(lang))
	}
	return secValidationData{Fields: fields, Reason: d.Reason}
}

// invalidParam 构造 SEC_001 字段校验错误（data.fields）。
func invalidParam(fields ...errcode.FieldError) *errcode.Error {
	return errcode.ErrSecInvalidParam.WithData(secValidationData{Fields: fields})
}

// invalidParamReason 构造 SEC_001 错误（data.fields + data.reason）。
func invalidParamReason(reason string, fields ...errcode.FieldError) *errcode.Error {
	return errcode.ErrSecInvalidParam.WithData(secValidationData{Fields: fields, Reason: reason})
}

// fieldErr 构造单项字段错误。
func fieldErr(field, zh, en string) errcode.FieldError {
	return errcode.Field(field, zh, en)
}

// riskItem 构造 SEC_004 data.risks 单项（message 为双语文本，响应层按语言选字）。
func riskItem(code, zh, en string) map[string]any {
	return map[string]any{"code": code, "message": i18n.B(zh, en)}
}

// riskItemExtra 构造附带机器字段的 SEC_004 data.risks 单项。
func riskItemExtra(code, zh, en string, extra map[string]any) map[string]any {
	item := riskItem(code, zh, en)
	for k, v := range extra {
		item[k] = v
	}
	return item
}

// confirmError 构造 SEC_004 强确认错误（data.risks 供前端二次确认弹层）。
func confirmError(risks []map[string]any, needNoKeysAck, needRemoveHomeConfirm bool) *errcode.Error {
	data := map[string]any{"risks": risks}
	if needNoKeysAck {
		data["needNoKeysAck"] = true
	}
	if needRemoveHomeConfirm {
		data["needRemoveHomeConfirm"] = true
	}
	return errcode.ErrSecConfirmRequired.WithData(data)
}

// cmdTimeoutOr 返回单命令超时。
func (s *Service) cmdTimeoutOr(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return s.cmdTimeout
}

// runCmd 执行外部命令（参数数组 R-08；带单命令超时）。
func (s *Service) runCmd(ctx context.Context, timeout time.Duration, env map[string]string, name string, args ...string) (string, error) {
	if s.runner == nil {
		return "", fmt.Errorf("security: command runner not wired")
	}
	cctx, cancel := context.WithTimeout(ctx, s.cmdTimeoutOr(timeout))
	defer cancel()
	return s.runner.Run(cctx, env, name, args...)
}

// runCmdStdin 经标准输入执行外部命令（密码仅 stdin，不进 argv/env）。
func (s *Service) runCmdStdin(ctx context.Context, timeout time.Duration, env map[string]string, name string, args []string, stdin string) (string, error) {
	if s.runner == nil {
		return "", fmt.Errorf("security: command runner not wired")
	}
	cctx, cancel := context.WithTimeout(ctx, s.cmdTimeoutOr(timeout))
	defer cancel()
	return s.runner.RunStdin(cctx, env, name, args, stdin)
}

// lookPath 探测可执行文件存在性。
func (s *Service) lookPath(name string) bool {
	if s.runner == nil {
		return false
	}
	return s.runner.LookPath(name) == nil
}

// sanitizeText 清理输出文本（去控制字符、单行、截断至 max 字节合法 UTF-8）。
func sanitizeText(s string, max int) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\n', '\r', '\t':
			b.WriteByte(' ')
		default:
			if r < 0x20 || r == 0x7f {
				continue
			}
			b.WriteRune(r)
		}
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if max > 0 {
		out = truncateUTF8Bytes(out, max)
	}
	return out
}

// sanitizeWithSecret 清理并抹去口令等敏感串（纵深防御：错误摘要绝不含密码）。
func sanitizeWithSecret(s, secret string, max int) string {
	if secret != "" {
		s = strings.ReplaceAll(s, secret, "***")
	}
	return sanitizeText(s, max)
}

// truncateUTF8Bytes 截断到不超过 max 字节且保持 UTF-8 合法。
func truncateUTF8Bytes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.ValidString(s[:cut]) {
		cut--
	}
	return s[:cut]
}

// firstLineOf 输出首个非空行（清理/截断；用于命令错误摘要）。
func firstLineOf(out, errText string, max int) string {
	src := out
	if strings.TrimSpace(src) == "" {
		src = errText
	}
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if t := sanitizeText(line, max); t != "" {
			return t
		}
	}
	if errText != "" {
		return sanitizeText(errText, max)
	}
	return ""
}

// backupRoot 是备份根目录（{面板数据目录}/security-backup）。
func (s *Service) backupRoot() string {
	return filepath.Join(s.dataDir, BackupRoot)
}

// backupFilePath 把原文件内容写入作用域备份目录（0700/0600；保留最近
// backupKeep 份；返回备份文件路径）。备份失败返回错误（调用方映射 SEC_005）。
func (s *Service) backupFilePath(scope, logicalPath string, data []byte) (string, error) {
	if s.dataDir == "" {
		return "", errors.New("security: panel data dir is not configured")
	}
	ts := s.clock().UTC().Format("20060102-150405")
	root := filepath.Join(s.backupRoot(), scope)
	base := path.Base(logicalPath)
	dirName := ts
	for i := 2; ; i++ {
		if _, err := s.fs.Stat(filepath.Join(root, dirName)); err != nil {
			break
		}
		dirName = fmt.Sprintf("%s-%d", ts, i)
	}
	dir := filepath.Join(root, dirName)
	if err := s.fs.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create backup dir: %w", err)
	}
	backupPath := filepath.Join(dir, base)
	if err := s.fs.WriteFile(backupPath, data, 0o600); err != nil {
		return "", fmt.Errorf("write backup file: %w", err)
	}
	s.pruneBackups(scope, base)
	return backupPath, nil
}

// pruneBackups 裁剪作用域内同一目标的旧备份（保留最近 backupKeep 份）。
func (s *Service) pruneBackups(scope, base string) {
	root := filepath.Join(s.backupRoot(), scope)
	entries, err := s.fs.ReadDir(root)
	if err != nil {
		return
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir {
			continue
		}
		if _, err := s.fs.Stat(filepath.Join(root, e.Name, base)); err == nil {
			names = append(names, e.Name)
		}
	}
	if len(names) <= s.backupKeep {
		return
	}
	sort.Strings(names)
	for _, old := range names[:len(names)-s.backupKeep] {
		if err := s.fs.RemoveAll(filepath.Join(root, old)); err != nil {
			slog.Warn("security: prune backup failed", "scope", scope, "dir", old, "err", err)
		}
	}
}

// restoreFile 恢复目标文件到修改前状态：原存在 → 原子写回原内容与原权限；
// 原不存在 → 删除新建文件（忽略不存在）。返回恢复是否成功。
func (s *Service) restoreFile(logicalPath string, original []byte, existed bool, origMode fs.FileMode) error {
	if existed {
		return s.fs.WriteFileAtomic(logicalPath, original, origMode)
	}
	if err := s.fs.Remove(logicalPath); err != nil && !errIsNotExist(err) {
		return err
	}
	return nil
}

// decodeJSONStrict 严格类型解析（不接受类型混淆；未知字段由调用方按场景处理）。
func decodeJSONStrict(raw json.RawMessage, out any) error {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	return dec.Decode(out)
}
