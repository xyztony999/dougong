package serversecurity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// fail2ban.go 承载 fail2ban 登录防护（FR-06~FR-09）：安装（经系统包通道异步
// 任务）、服务启停/自启、sshd jail 5 参数读取与写回（受管文件 99-dougong-sshd.local
// + fail2ban-client -t 校验 + 重启回滚）、封禁列表查看与解封、状态与日志读取。

var fail2banVersionPattern = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?`)

// fail2banInstalled 已装判定：fail2ban-client 可执行存在 + fail2ban.service 单元
// 存在（GetUnit 非 ErrUnitNotFound，D-09）。
func (s *Service) fail2banInstalled(ctx context.Context) bool {
	if !s.lookPath(Fail2banClientBin) {
		return false
	}
	if s.sysd == nil {
		return false
	}
	_, err := s.sysd.GetUnit(ctx, Fail2banUnit)
	if err == nil {
		return true
	}
	return !errors.Is(err, sysd.ErrUnitNotFound)
}

// fail2banUnitStatus 读取 fail2ban.service 单元状态（读取失败全 null 不虚构）。
func (s *Service) fail2banUnitStatus(ctx context.Context) UnitStatus {
	u := UnitStatus{UnitName: Fail2banUnit}
	if s.sysd == nil {
		return u
	}
	d, err := s.sysd.GetUnit(ctx, Fail2banUnit)
	if err != nil {
		return u
	}
	u.ActiveState = strPtrOrNil(d.ActiveState)
	u.SubState = strPtrOrNil(d.SubState)
	u.EnabledState = strPtrOrNil(d.EnabledState)
	return u
}

// unitPointerOrNil 三态字段全空时返回 nil。
func unitPointerOrNil(u UnitStatus) *UnitStatus {
	if u.ActiveState == nil && u.SubState == nil && u.EnabledState == nil {
		return nil
	}
	return &u
}

// parseFail2banVersion 解析 `fail2ban-client --version` 输出中的版本号。
func parseFail2banVersion(out string) string {
	if m := fail2banVersionPattern.FindString(out); m != "" {
		return m
	}
	return ""
}

// parseFail2banStatusJails 解析 `fail2ban-client status` 的 Jail list 行。
func parseFail2banStatusJails(out string) []string {
	idx := strings.Index(out, "Jail list:")
	if idx < 0 {
		return []string{}
	}
	rest := out[idx+len("Jail list:"):]
	if nl := strings.IndexAny(rest, "\r\n"); nl >= 0 {
		rest = rest[:nl]
	}
	out2 := make([]string, 0)
	for _, part := range strings.Split(rest, ",") {
		name := strings.TrimSpace(part)
		name = strings.TrimPrefix(name, "`-")
		name = strings.TrimPrefix(name, "|-")
		name = strings.TrimSpace(name)
		if name != "" {
			out2 = append(out2, name)
		}
	}
	return out2
}

// parseFail2banJailCount 解析 `fail2ban-client status <jail>` 的 Currently banned 计数。
func parseFail2banJailCount(out string) (int, bool) {
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if idx := strings.Index(raw, "Currently banned:"); idx >= 0 {
			val := strings.TrimSpace(raw[idx+len("Currently banned:"):])
			if n, err := strconv.Atoi(val); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

// parseFail2banBannedIPs 解析 sshd jail 封禁 IP 列表（Banned IP list 行优先，
// 回退 Currently banned 计数；解析失败返回错误 → SEC_020）。
func parseFail2banBannedIPs(out string) ([]string, error) {
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if idx := strings.Index(raw, "Banned IP list:"); idx >= 0 {
			rest := strings.TrimSpace(raw[idx+len("Banned IP list:"):])
			ips := make([]string, 0)
			for _, f := range strings.Fields(rest) {
				ips = append(ips, f)
			}
			return ips, nil
		}
	}
	if count, ok := parseFail2banJailCount(out); ok {
		if count == 0 {
			return []string{}, nil
		}
		return nil, fmt.Errorf("banned count is %d but Banned IP list is missing", count)
	}
	return nil, errors.New("cannot parse sshd jail status output")
}

// parseJailParamsFile 解析受管 jail 文件的 [sshd] 段受管 5 键（缺失键按默认回显）。
func parseJailParamsFile(content string) (JailParams, error) {
	p := JailParams{
		Enabled: fail2banDefaultParams.Enabled, Maxretry: fail2banDefaultParams.Maxretry,
		Findtime: fail2banDefaultParams.Findtime, Bantime: fail2banDefaultParams.Bantime,
		IgnoreIP: []string{},
	}
	section := ""
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		if section != Fail2banJailName {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(k))
		val := strings.TrimSpace(v)
		switch key {
		case "enabled":
			if b, err := parseFail2banBool(val); err == nil {
				p.Enabled = b
			} else {
				return JailParams{}, fmt.Errorf("invalid enabled value %q", val)
			}
		case "maxretry":
			n, err := strconv.Atoi(val)
			if err != nil {
				return JailParams{}, fmt.Errorf("invalid maxretry value %q", val)
			}
			p.Maxretry = n
		case "findtime":
			n, err := strconv.Atoi(val)
			if err != nil {
				return JailParams{}, fmt.Errorf("invalid findtime value %q", val)
			}
			p.Findtime = n
		case "bantime":
			n, err := strconv.Atoi(val)
			if err != nil {
				return JailParams{}, fmt.Errorf("invalid bantime value %q", val)
			}
			p.Bantime = n
		case "ignoreip":
			items := make([]string, 0)
			for _, f := range strings.FieldsFunc(val, func(r rune) bool { return r == ' ' || r == '\t' || r == ',' }) {
				if f != "" {
					items = append(items, f)
				}
			}
			p.IgnoreIP = items
		}
	}
	if p.IgnoreIP == nil {
		p.IgnoreIP = []string{}
	}
	return p, nil
}

func parseFail2banBool(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "yes", "1":
		return true, nil
	case "false", "no", "0":
		return false, nil
	}
	return false, fmt.Errorf("invalid boolean %q", v)
}

// renderJailParamsFile 渲染受管 jail 文件（仅 [sshd] 段与受管 5 键；空 ignoreip 省略）。
func renderJailParamsFile(p JailParams) string {
	lines := []string{
		"[" + Fail2banJailName + "]",
		"enabled = " + strconv.FormatBool(p.Enabled),
		"maxretry = " + strconv.Itoa(p.Maxretry),
		"findtime = " + strconv.Itoa(p.Findtime),
		"bantime = " + strconv.Itoa(p.Bantime),
	}
	if len(p.IgnoreIP) > 0 {
		lines = append(lines, "ignoreip = "+strings.Join(p.IgnoreIP, " "))
	}
	return strings.Join(lines, "\n") + "\n"
}

// validateIPCidr 校验合法 IPv4/IPv6 地址或 CIDR（拒绝主机名/通配/空白/空串）。
func validateIPCidr(s string) bool {
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	if strings.Contains(s, "/") {
		ip, _, err := net.ParseCIDR(s)
		return err == nil && ip != nil
	}
	return net.ParseIP(s) != nil
}

// validateIPLiteral 校验合法 IPv4/IPv6 字面量（禁止空格/前缀/主机名/掩码）。
func validateIPLiteral(s string) bool {
	if s == "" || strings.ContainsAny(s, " \t\r\n%/") {
		return false
	}
	return net.ParseIP(s) != nil
}

// parseJailParamsUpdate 严格解析 jail/update 的 params（未知键/类型错/范围错 → SEC_001）。
func parseJailParamsUpdate(raw json.RawMessage) (params JailParams, present map[string]bool, err *errcode.Error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return JailParams{}, nil, invalidParam(fieldErr("params", "params 不能为空", "params is required"))
	}
	var m map[string]json.RawMessage
	if jerr := json.Unmarshal([]byte(trimmed), &m); jerr != nil {
		return JailParams{}, nil, invalidParam(fieldErr("params", "params 必须为对象", "params must be an object"))
	}
	if len(m) == 0 {
		return JailParams{}, nil, invalidParam(fieldErr("params", "params 至少包含 1 个受管参数", "params must contain at least one managed parameter"))
	}
	out := fail2banDefaultParams
	out.IgnoreIP = []string{}
	pres := make(map[string]bool, len(m))
	var errs []errcode.FieldError
	for key, val := range m {
		field := "params." + key
		switch key {
		case "enabled":
			b, ok := parseJSONBoolStrict(val)
			if !ok {
				errs = append(errs, fieldErr(field, "须为布尔值", "must be a boolean"))
				continue
			}
			out.Enabled = b
		case "maxretry":
			n, ok := parseJSONIntStrict(val)
			if !ok || n < 1 || n > 20 {
				errs = append(errs, fieldErr(field, "须为 1~20 的整数", "must be an integer between 1 and 20"))
				continue
			}
			out.Maxretry = n
		case "findtime":
			n, ok := parseJSONIntStrict(val)
			if !ok || n < 60 || n > 31536000 {
				errs = append(errs, fieldErr(field, "须为 60~31536000 的整数（秒）", "must be an integer between 60 and 31536000 (seconds)"))
				continue
			}
			out.Findtime = n
		case "bantime":
			n, ok := parseJSONIntStrict(val)
			if !ok || n < 60 || n > 31536000 {
				errs = append(errs, fieldErr(field, "须为 60~31536000 的整数（秒）", "must be an integer between 60 and 31536000 (seconds)"))
				continue
			}
			out.Bantime = n
		case "ignoreip":
			var list []string
			if jerr := json.Unmarshal(val, &list); jerr != nil {
				errs = append(errs, fieldErr(field, "须为 IP/CIDR 字符串数组", "must be an array of IP/CIDR strings"))
				continue
			}
			if len(list) > 64 {
				errs = append(errs, fieldErr(field, "最多 64 项", "at most 64 entries"))
				continue
			}
			if list == nil {
				list = []string{}
			}
			bad := false
			for _, item := range list {
				if !validateIPCidr(item) {
					bad = true
					break
				}
			}
			if bad {
				errs = append(errs, fieldErr(field, "包含非法 IP/CIDR（拒绝主机名、通配与空白项）", "contains an invalid IP/CIDR (hostnames, wildcards and blanks are rejected)"))
				continue
			}
			out.IgnoreIP = list
		default:
			errs = append(errs, fieldErr(field, "未知的 jail 参数", "unknown jail parameter"))
			continue
		}
		pres[key] = true
	}
	if len(errs) > 0 {
		return JailParams{}, nil, invalidParam(errs...)
	}
	return out, pres, nil
}

// Fail2banStatus GET /security/fail2ban/status（FR-09）。
func (s *Service) Fail2banStatus(ctx context.Context) (*Fail2banStatusData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	data := &Fail2banStatusData{
		Unit:        UnitStatus{UnitName: Fail2banUnit},
		Jails:       []Fail2banJailItem{},
		GeneratedAt: s.now(),
	}
	if !s.fail2banInstalled(ctx) {
		reason := "fail2ban 未安装"
		data.JailsReason = &reason
		return data, nil
	}
	data.Installed = true
	if out, err := s.runCmd(ctx, 0, nil, Fail2banClientBin, "--version"); err == nil {
		if v := parseFail2banVersion(out); v != "" {
			data.Version = &v
		}
	}
	unit := s.fail2banUnitStatus(ctx)
	data.Unit = unit
	active := unit.ActiveState != nil && *unit.ActiveState == "active"
	if !active {
		reason := "fail2ban 服务未运行"
		data.JailsAvailable = false
		data.JailsReason = &reason
		return data, nil
	}
	out, err := s.runCmd(ctx, 0, nil, Fail2banClientBin, "status")
	if err != nil {
		reason := "读取 fail2ban 状态失败：" + firstLineOf(out, err.Error(), 160)
		data.JailsAvailable = false
		data.JailsReason = &reason
		return data, nil
	}
	names := parseFail2banStatusJails(out)
	jails := make([]Fail2banJailItem, 0, len(names))
	for i, name := range names {
		if i >= 20 {
			break
		}
		item := Fail2banJailItem{Name: name}
		enabled := true
		item.Enabled = &enabled
		if jout, jerr := s.runCmd(ctx, 0, nil, Fail2banClientBin, "status", name); jerr == nil {
			if cnt, ok := parseFail2banJailCount(jout); ok {
				v := cnt
				item.BannedCount = &v
			}
		}
		jails = append(jails, item)
	}
	data.Jails = jails
	data.JailsAvailable = true
	data.JailsReason = nil
	return data, nil
}

// Fail2banLogs GET /security/fail2ban/logs（FR-09）：文件尾部优先，journal 回退。
func (s *Service) Fail2banLogs(ctx context.Context, linesRaw string) (*Fail2banLogData, error) {
	limit := Fail2banLogMaxLines
	if strings.TrimSpace(linesRaw) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(linesRaw))
		if err != nil || n < 1 || n > Fail2banLogMaxLines {
			return nil, invalidParam(fieldErr("lines", "lines 须为 1~200 的整数", "lines must be an integer between 1 and 200"))
		}
		limit = n
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	data := &Fail2banLogData{
		Source: nil, Lines: []string{}, Unavailable: false, Reason: nil, GeneratedAt: s.now(),
	}
	if !s.fail2banInstalled(ctx) {
		reason := "fail2ban 未安装"
		data.Unavailable = true
		data.Reason = &reason
		return data, nil
	}
	// 优先白名单日志文件（常规文件非符号链接；读尾部 ≤2 MiB 取最后 ≤limit 行）。
	if meta, lerr := s.fs.Lstat(Fail2banLogFile); lerr == nil && !meta.IsSymlink && meta.IsRegular {
		if raw, rerr := s.fs.ReadFileTail(Fail2banLogFile, Fail2banLogMaxReadBytes); rerr == nil {
			source := "file"
			data.Source = &source
			data.Lines = tailLogLines(string(raw), limit)
			return data, nil
		}
	}
	// 回退 journal（unit=fail2ban.service）。
	if s.journal != nil {
		if entries, jerr := s.journal.Read(ctx, Fail2banUnit, "", limit); jerr == nil {
			out := make([]string, 0, len(entries))
			for _, e := range entries {
				msg := e.Message
				if msg == "" {
					msg = e.TS.UTC().Format("2006-01-02T15:04:05Z")
				}
				out = append(out, truncateUTF8Bytes(msg, 4096))
			}
			if len(out) > limit {
				out = out[len(out)-limit:]
			}
			source := "journal"
			data.Source = &source
			data.Lines = out
			return data, nil
		}
	}
	reason := "fail2ban 日志不可读（文件与 journal 均不可用）"
	data.Unavailable = true
	data.Reason = &reason
	return data, nil
}

// tailLogLines 取文本尾部最后 limit 行（单行 ≤4096 字节）。
func tailLogLines(content string, limit int) []string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if limit > 0 && len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, truncateUTF8Bytes(line, 4096))
	}
	return out
}

// Fail2banInstall POST /security/fail2ban/install（FR-06 / FR-01）：异步任务
// fail2ban_install；已安装幂等返回（不要求确认、不建任务、不记审计）。
func (s *Service) Fail2banInstall(ctx context.Context, actor *authsvc.Identity, req ConfirmRequest) (*Fail2banInstallResult, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeFail2ban)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	if s.fail2banInstalled(ctx) {
		return &Fail2banInstallResult{Installed: true, AlreadyInstalled: true}, nil
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItem("install_package", riskMsgInstallPackage, "fail2ban will be installed via the system package manager")}
		return nil, confirmError(risks, false, false)
	}
	if s.pkg == nil {
		return nil, secPackageChannelUnavailable("package_channel_not_wired")
	}
	if ch := s.pkg.DetectSystemChannel(); !ch.Available {
		return nil, secPackageChannelUnavailable(ch.Reason)
	}
	taskID, cerr := s.createTask(ctx, actor, TaskActionFail2banInstall, []string{"fail2ban"})
	if cerr != nil {
		return nil, cerr
	}
	action := TaskActionFail2banInstall
	status := TaskStatusPending
	return &Fail2banInstallResult{
		Installed: false, AlreadyInstalled: false, TaskID: &taskID, Action: &action, Status: &status,
	}, nil
}

// Fail2banServiceOp POST /security/fail2ban/{start|stop|restart|enable|disable}（FR-06）。
func (s *Service) Fail2banServiceOp(ctx context.Context, actor *authsvc.Identity, action string, req ConfirmRequest) (*Fail2banServiceResult, error) {
	switch action {
	case "start", "stop", "restart", "enable", "disable":
	default:
		return nil, invalidParam(fieldErr("action", "不支持的服务操作", "unsupported service action"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeFail2ban)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	if !s.fail2banInstalled(ctx) {
		return nil, errcode.ErrSecFail2banNotInstalled
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("fail2ban_service",
			"将对 fail2ban 服务执行 "+action+" 操作", "The fail2ban service will be operated: "+action,
			map[string]any{"action": action})}
		return nil, confirmError(risks, false, false)
	}
	if s.sysd == nil {
		return nil, secServiceFailed(action)
	}
	switch action {
	case "start":
		if res, err := s.sysd.StartUnit(ctx, Fail2banUnit); err != nil || !res.Succeeded {
			return nil, secServiceFailed(action)
		}
	case "stop":
		if res, err := s.sysd.StopUnit(ctx, Fail2banUnit); err != nil || !res.Succeeded {
			return nil, secServiceFailed(action)
		}
	case "restart":
		if res, err := s.sysd.RestartUnit(ctx, Fail2banUnit); err != nil || !res.Succeeded {
			return nil, secServiceFailed(action)
		}
	case "enable":
		if err := s.sysd.EnableUnit(ctx, Fail2banUnit); err != nil {
			return nil, secServiceFailed(action)
		}
	case "disable":
		if err := s.sysd.DisableUnit(ctx, Fail2banUnit); err != nil {
			return nil, secServiceFailed(action)
		}
	}
	unit := s.fail2banUnitStatus(ctx)
	s.recordAudit(ctx, actor, AuditActionFail2banServiceChanged, ObjectTypeFail2banService, Fail2banUnit, map[string]any{
		"action": action, "activeState": unit.ActiveState, "enabledState": unit.EnabledState,
	}, "success")
	return &Fail2banServiceResult{Action: action, Unit: unit}, nil
}

// JailGet GET /security/jail/get（FR-07）。
func (s *Service) JailGet(ctx context.Context) (*JailGetData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	data := &JailGetData{
		Jail: Fail2banJailName, ManagedFile: Fail2banJailFile, GeneratedAt: s.now(),
	}
	if !s.fail2banInstalled(ctx) {
		return data, nil
	}
	data.Installed = true
	content, exists, err := s.readWhitelistedRegular(Fail2banJailFile)
	if err != nil {
		return nil, secFileIO("jail_file_unreadable", sanitizeText(err.Error(), 200))
	}
	data.ManagedFileExists = exists
	params := fail2banDefaultParams
	params.IgnoreIP = []string{}
	if exists {
		parsed, perr := parseJailParamsFile(string(content))
		if perr != nil {
			return nil, secFileIO("jail_file_corrupt", sanitizeText(perr.Error(), 200))
		}
		params = parsed
	}
	p := params
	data.Params = &p
	return data, nil
}

// JailUpdate POST /security/jail/update（FR-07）：备份→原子写→fail2ban-client -t
// 校验→失败回滚→重启→失败回滚；幂等 changed=false。
func (s *Service) JailUpdate(ctx context.Context, actor *authsvc.Identity, req JailUpdateRequest) (*JailUpdateResult, error) {
	return s.jailUpdate(ctx, actor, req.Params, req.ConfirmDanger, false, false, false)
}

// jailUpdate 是 sshd jail 参数写回内部实现（skipConfirm/suppressAudit/lockHeld
// 供巡检一键修复复用同一写回管线）。
func (s *Service) jailUpdate(ctx context.Context, actor *authsvc.Identity, rawParams json.RawMessage, confirmDanger, skipConfirm, suppressAudit, lockHeld bool) (*JailUpdateResult, error) {
	update, present, verr := parseJailParamsUpdate(rawParams)
	if verr != nil {
		return nil, verr
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if !lockHeld {
		unlock, lerr := s.lockScope(LockScopeFail2ban)
		if lerr != nil {
			return nil, lerr
		}
		defer unlock()
	}
	if !s.fail2banInstalled(ctx) {
		return nil, errcode.ErrSecFail2banNotInstalled
	}
	if !skipConfirm && !confirmDanger {
		risks := []map[string]any{riskItem("fail2ban_jail_update",
			"将修改 sshd jail 参数并重启 fail2ban 服务",
			"The sshd jail parameters will be updated and fail2ban will be restarted")}
		return nil, confirmError(risks, false, false)
	}
	content, exists, rerr := s.readWhitelistedRegular(Fail2banJailFile)
	if rerr != nil {
		return nil, secFileIO("jail_file_unreadable", sanitizeText(rerr.Error(), 200))
	}
	merged := fail2banDefaultParams
	merged.IgnoreIP = []string{}
	if exists {
		parsed, perr := parseJailParamsFile(string(content))
		if perr != nil {
			return nil, secFileIO("jail_file_corrupt", sanitizeText(perr.Error(), 200))
		}
		merged = parsed
	}
	if present["enabled"] {
		merged.Enabled = update.Enabled
	}
	if present["maxretry"] {
		merged.Maxretry = update.Maxretry
	}
	if present["findtime"] {
		merged.Findtime = update.Findtime
	}
	if present["bantime"] {
		merged.Bantime = update.Bantime
	}
	if present["ignoreip"] {
		merged.IgnoreIP = append([]string{}, update.IgnoreIP...)
	}
	if merged.IgnoreIP == nil {
		merged.IgnoreIP = []string{}
	}
	newContent := renderJailParamsFile(merged)
	// 幂等：渲染内容与现有文件完全相同 → changed=false（不写不重启不记审计）。
	if exists && string(content) == newContent {
		return &JailUpdateResult{
			Changed: false, Params: merged, BackupFile: nil, Unit: unitPointerOrNil(s.fail2banUnitStatus(ctx)),
		}, nil
	}
	origMode := fs.FileMode(0o644)
	if meta, serr := s.fs.Stat(Fail2banJailFile); serr == nil {
		origMode = meta.Mode.Perm()
	}
	if origMode == 0 {
		origMode = 0o644
	}
	backupFile := ""
	if exists {
		bp, berr := s.backupFilePath("fail2ban", Fail2banJailFile, content)
		if berr != nil {
			return nil, secBackupFailed("fail2ban_jail")
		}
		backupFile = bp
	}
	if merr := s.fs.MkdirAll("/etc/fail2ban/jail.d", 0o755); merr != nil {
		return nil, secFileIO("mkdir_failed", sanitizeText(merr.Error(), 200))
	}
	if werr := s.fs.WriteFileAtomic(Fail2banJailFile, []byte(newContent), origMode); werr != nil {
		return nil, secFileIO("write_failed", sanitizeText(werr.Error(), 200))
	}
	rollback := func() error {
		return s.restoreFile(Fail2banJailFile, content, exists, origMode)
	}
	if tout, terr := s.runCmd(ctx, 0, nil, Fail2banClientBin, "-t"); terr != nil {
		detail := firstLineOf(tout, terr.Error(), 200)
		if berr := rollback(); berr != nil {
			return nil, secRollbackFailed("fail2ban_jail", sanitizeText(berr.Error(), 200))
		}
		// 回滚后复验原配置，尽力而为（不改写已回滚结论）。
		_, _ = s.runCmd(ctx, 0, nil, Fail2banClientBin, "-t")
		return nil, secValidationRolledBack("fail2ban_jail", detail)
	}
	if s.sysd == nil {
		if berr := rollback(); berr != nil {
			return nil, secRollbackFailed("fail2ban_jail", sanitizeText(berr.Error(), 200))
		}
		return nil, secReloadRolledBack("fail2ban_jail")
	}
	if res, rerr := s.sysd.RestartUnit(ctx, Fail2banUnit); rerr != nil || !res.Succeeded {
		if berr := rollback(); berr != nil {
			return nil, secRollbackFailed("fail2ban_jail", sanitizeText(berr.Error(), 200))
		}
		_, _ = s.sysd.RestartUnit(ctx, Fail2banUnit) // 尽力重启原配置
		return nil, secReloadRolledBack("fail2ban_jail")
	}
	// 状态确认（读取失败不改变已成功保存的结果，unit=null）。
	unitPtr := unitPointerOrNil(s.fail2banUnitStatus(ctx))
	var backupPtr *string
	if backupFile != "" {
		bf := backupFile
		backupPtr = &bf
	}
	changedKeys := make([]string, 0, len(present))
	for _, k := range []string{"enabled", "maxretry", "findtime", "bantime", "ignoreip"} {
		if present[k] {
			changedKeys = append(changedKeys, k)
		}
	}
	if !suppressAudit {
		s.recordAudit(ctx, actor, AuditActionFail2banJailUpdated, ObjectTypeFail2banJail, Fail2banJailName, map[string]any{
			"changedKeys": changedKeys,
			"params": map[string]any{
				"enabled": merged.Enabled, "maxretry": merged.Maxretry, "findtime": merged.Findtime,
				"bantime": merged.Bantime, "ignoreipCount": len(merged.IgnoreIP),
			},
			"backupFile": backupPtr, "restarted": true,
		}, "success")
	}
	return &JailUpdateResult{Changed: true, Params: merged, BackupFile: backupPtr, Unit: unitPtr}, nil
}

// readSshdBannedIPs 读取 sshd jail 当前封禁 IP 列表（SEC_020 on failure）。
func (s *Service) readSshdBannedIPs(ctx context.Context) ([]string, error) {
	out, err := s.runCmd(ctx, 0, nil, Fail2banClientBin, "status", Fail2banJailName)
	if err != nil {
		return nil, secCmdFailed(firstLineOf(out, err.Error(), 200))
	}
	ips, perr := parseFail2banBannedIPs(out)
	if perr != nil {
		return nil, secCmdFailed(sanitizeText(perr.Error(), 200))
	}
	return ips, nil
}

// BanList GET /security/ban/list（FR-08）。
func (s *Service) BanList(ctx context.Context) (*Fail2banBanListData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	data := &Fail2banBanListData{
		Sshd:        Fail2banSshdBans{Name: Fail2banJailName, BannedIPs: []string{}, BannedCount: 0},
		Jails:       []Fail2banJailItem{},
		GeneratedAt: s.now(),
	}
	installed := s.fail2banInstalled(ctx)
	data.Installed = installed
	if !installed {
		return data, nil
	}
	unit := s.fail2banUnitStatus(ctx)
	data.Running = unit.ActiveState != nil && *unit.ActiveState == "active"
	if !data.Running {
		return data, nil
	}
	out, err := s.runCmd(ctx, 0, nil, Fail2banClientBin, "status")
	if err != nil {
		return nil, secCmdFailed(firstLineOf(out, err.Error(), 200))
	}
	names := parseFail2banStatusJails(out)
	ips, ipsErr := s.readSshdBannedIPs(ctx)
	if ipsErr != nil {
		return nil, ipsErr
	}
	if ips == nil {
		ips = []string{}
	}
	data.Sshd = Fail2banSshdBans{Name: Fail2banJailName, BannedIPs: ips, BannedCount: len(ips)}
	sshdSeen := false
	for i, name := range names {
		if i >= 20 {
			break
		}
		item := Fail2banJailItem{Name: name}
		enabled := true
		item.Enabled = &enabled
		if name == Fail2banJailName {
			sshdSeen = true
			cnt := len(ips)
			item.BannedCount = &cnt
		} else if jout, jerr := s.runCmd(ctx, 0, nil, Fail2banClientBin, "status", name); jerr == nil {
			if cnt, ok := parseFail2banJailCount(jout); ok {
				v := cnt
				item.BannedCount = &v
			}
		}
		data.Jails = append(data.Jails, item)
	}
	if !sshdSeen {
		cnt := len(ips)
		enabled := true
		data.Jails = append([]Fail2banJailItem{{Name: Fail2banJailName, Enabled: &enabled, BannedCount: &cnt}}, data.Jails...)
	}
	return data, nil
}

// BanUnban POST /security/ban/unban（FR-08）：仅 sshd jail 且在列 IP。
func (s *Service) BanUnban(ctx context.Context, actor *authsvc.Identity, req BanUnbanRequest) (*BanUnbanResult, error) {
	ip := req.IP
	if !validateIPLiteral(ip) || strings.TrimSpace(ip) != ip {
		return nil, invalidParam(fieldErr("ip", "IP 须为合法 IPv4/IPv6 地址字面量（不允许空格、掩码或主机名）",
			"ip must be a valid IPv4/IPv6 literal (no spaces, masks or hostnames)"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeFail2ban)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	if !s.fail2banInstalled(ctx) {
		return nil, errcode.ErrSecFail2banNotInstalled
	}
	unit := s.fail2banUnitStatus(ctx)
	running := unit.ActiveState != nil && *unit.ActiveState == "active"
	if !running {
		return nil, errcode.ErrSecFail2banNotRunning
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("ban_unban",
			"将解封 IP "+ip, "The IP "+ip+" will be unbanned", map[string]any{"ip": ip})}
		return nil, confirmError(risks, false, false)
	}
	banned, berr := s.readSshdBannedIPs(ctx)
	if berr != nil {
		return nil, berr
	}
	matched := ""
	for _, b := range banned {
		if b == ip {
			matched = b
			break
		}
	}
	if matched == "" {
		// 兼容 IPv6/IPv4 等价表示差异。
		reqIP := net.ParseIP(ip)
		for _, b := range banned {
			if reqIP != nil && reqIP.Equal(net.ParseIP(b)) {
				matched = b
				break
			}
		}
	}
	if matched == "" {
		return nil, errcode.ErrSecBanNotFound.WithData(map[string]any{"ip": ip})
	}
	out, uerr := s.runCmd(ctx, 0, nil, Fail2banClientBin, "set", Fail2banJailName, "unbanip", matched)
	if uerr != nil {
		return nil, secCmdFailed(firstLineOf(out, uerr.Error(), 200))
	}
	latest, lerr2 := s.readSshdBannedIPs(ctx)
	if lerr2 != nil || latest == nil {
		latest = make([]string, 0, len(banned))
		for _, b := range banned {
			if b != matched {
				latest = append(latest, b)
			}
		}
	}
	s.recordAudit(ctx, actor, AuditActionFail2banBanRemoved, ObjectTypeFail2banBan, matched, map[string]any{
		"jail": Fail2banJailName, "ip": matched,
	}, "success")
	return &BanUnbanResult{IP: ip, Unbanned: true, BannedIPs: latest}, nil
}
