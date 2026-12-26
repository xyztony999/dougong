package serversecurity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// check.go 承载安全基线巡检（FR-15）与一键修复（FR-16）：12 项实时只读扫描
// （不落库、不缓存、不定时、无历史；单项超时 5s / 整体 30s；依赖缺失或超时
// 如实 unknown 不伪造 pass）；一键修复仅接受可修复集合且当前 fixable=true 的
// 项，逐项复用 SSH / fail2ban / 公钥权限写回管线，单项失败不阻断其他项，
// 完成后自动复扫并随响应返回最新 scan。

// checkItemBase 构造巡检项基础字段（fixable/fixAction 静态映射，fail2ban_status 动态处理）。
func checkItemBase(id string) SecurityCheckItem {
	item := SecurityCheckItem{ID: id, Name: checkNames[id]}
	if fa, ok := checkFixableIDs[id]; ok && id != "fail2ban_status" {
		item.Fixable = true
		v := fa
		item.FixAction = &v
	}
	return item
}

// unknownCheckItem 构造 unknown 巡检项（含 reason）。
func unknownCheckItem(id, reason string) SecurityCheckItem {
	item := checkItemBase(id)
	item.Status = CheckStatusUnknown
	r := reason
	item.Reason = &r
	item.Evidence = "无法判定：" + reason
	item.Suggestion = "请检查相关依赖或权限后重试"
	return item
}

// isLoginCapableShell 判定 shell 是否可交互登录（nologin/false 等视为不可登录）。
func isLoginCapableShell(shell string, shells []string) bool {
	s := strings.TrimSpace(shell)
	if s == "" {
		return false
	}
	base := s
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	switch base {
	case "nologin", "false", "sync", "shutdown", "halt":
		return false
	}
	if len(shells) > 0 {
		return containsString(shells, s)
	}
	return true
}

// sshValuesForCheck 读取 sshd -T 生效值（用于巡检 3~7 项；失败返回 reason）。
func (s *Service) sshValuesForCheck(ctx context.Context) (sshValues, bool, string) {
	if !s.lookPath("sshd") {
		return sshValues{}, false, "sshd_unavailable"
	}
	out, err := s.runCmd(ctx, 0, nil, "sshd", "-T")
	if err != nil {
		return sshValues{}, false, "sshd_t_failed"
	}
	v, _, perr := parseSshdTOutput(out)
	if perr != nil {
		return sshValues{}, false, "sshd_t_parse_failed"
	}
	return v, true, ""
}

// runCheckItem 在单项超时内执行单项检查（超时视为 unknown 并附 reason；
// 全部依赖调用尊重 ctx，无额外 goroutine）。
func (s *Service) runCheckItem(ctx context.Context, id string, fn func(context.Context) SecurityCheckItem) SecurityCheckItem {
	ictx, cancel := context.WithTimeout(ctx, s.scanItemTO)
	defer cancel()
	item := fn(ictx)
	if ictx.Err() == context.DeadlineExceeded {
		// 超时 → unknown（不伪造 pass）。
		return unknownCheckItem(id, "item_timeout")
	}
	return item
}

// runScan 执行 12 项只读巡检（顺序执行；每项独立超时；整体上限 30s）。
func (s *Service) runScan(ctx context.Context) *SecurityCheckScanData {
	scanCtx, cancel := context.WithTimeout(ctx, s.scanTimeout)
	defer cancel()
	items := make([]SecurityCheckItem, 0, len(CheckIDs))
	for _, id := range CheckIDs {
		itemID := id
		items = append(items, s.runCheckItem(scanCtx, itemID, func(ictx context.Context) SecurityCheckItem {
			return s.checkOne(ictx, itemID)
		}))
	}
	summary := CheckSummary{}
	for _, it := range items {
		switch it.Status {
		case CheckStatusRisk:
			summary.Risk++
		case CheckStatusInfo:
			summary.Info++
		case CheckStatusPass:
			summary.Pass++
		default:
			summary.Unknown++
		}
	}
	return &SecurityCheckScanData{Items: items, Summary: summary, ScannedAt: s.now()}
}

// checkOne 分发单个巡检项。
func (s *Service) checkOne(ctx context.Context, id string) SecurityCheckItem {
	switch id {
	case "empty_password":
		return s.checkEmptyPassword(ctx)
	case "uid_zero_extra":
		return s.checkUIDZeroExtra(ctx)
	case "root_ssh_login":
		return s.checkRootSSHLogin(ctx)
	case "password_auth_enabled":
		return s.checkPasswordAuthEnabled(ctx)
	case "permit_empty_passwords":
		return s.checkPermitEmptyPasswords(ctx)
	case "max_auth_tries":
		return s.checkMaxAuthTries(ctx)
	case "ssh_port":
		return s.checkSSHPort(ctx)
	case "open_ports_firewall":
		return s.checkOpenPortsFirewall(ctx)
	case "security_updates":
		return s.checkSecurityUpdates(ctx)
	case "selinux_apparmor":
		return s.checkSELinuxAppArmor(ctx)
	case "fail2ban_status":
		return s.checkFail2banStatus(ctx)
	case "authorized_keys_permission":
		return s.checkAuthorizedKeysPermission(ctx)
	}
	return unknownCheckItem(id, "unknown_check_id")
}

func (s *Service) checkEmptyPassword(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("empty_password")
	passwd, err := s.readPasswd()
	if err != nil {
		return unknownCheckItem("empty_password", "passwd_unreadable")
	}
	shadow, ok := s.readShadow()
	if !ok {
		return unknownCheckItem("empty_password", "shadow_unavailable")
	}
	// 登录 shell 列表读取失败时由 isLoginCapableShell 的内置兜底清单判定。
	shells, _ := s.readShells()
	names := make([]string, 0)
	for _, u := range passwd {
		if !isLoginCapableShell(u.Shell, shells) {
			continue
		}
		if entry, exists := shadow[u.Name]; exists && entry.Password == "" {
			names = append(names, u.Name)
		}
	}
	if len(names) > 0 {
		item.Status = CheckStatusRisk
		item.Evidence = "存在空口令账号：" + strings.Join(names, ", ")
		item.Suggestion = "为这些账号设置密码或锁定账号"
	} else {
		item.Status = CheckStatusPass
		item.Evidence = "未发现空口令账号"
		item.Suggestion = "保持"
	}
	return item
}

func (s *Service) checkUIDZeroExtra(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("uid_zero_extra")
	passwd, err := s.readPasswd()
	if err != nil {
		return unknownCheckItem("uid_zero_extra", "passwd_unreadable")
	}
	extra := make([]string, 0)
	for _, u := range passwd {
		if u.UID == 0 && u.Name != UserReservedName {
			extra = append(extra, u.Name)
		}
	}
	if len(extra) > 0 {
		item.Status = CheckStatusRisk
		item.Evidence = "发现多余 UID 0 账号：" + strings.Join(extra, ", ")
		item.Suggestion = "确认这些账号用途，不再需要时删除或更改 UID"
	} else {
		item.Status = CheckStatusPass
		item.Evidence = "未发现多余 UID 0 账号"
		item.Suggestion = "保持"
	}
	return item
}

func (s *Service) checkRootSSHLogin(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("root_ssh_login")
	vals, ok, reason := s.sshValuesForCheck(ctx)
	if !ok {
		return unknownCheckItem("root_ssh_login", reason)
	}
	val := vals.PermitRootLogin
	if val == PermitRootYes {
		item.Status = CheckStatusRisk
		item.Evidence = "PermitRootLogin=" + val
		item.Suggestion = "建议设置为 prohibit-password（仅允许密钥登录）"
		return item
	}
	item.Status = CheckStatusPass
	item.Evidence = "PermitRootLogin=" + val
	item.Suggestion = "保持"
	return item
}

func (s *Service) checkPasswordAuthEnabled(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("password_auth_enabled")
	vals, ok, reason := s.sshValuesForCheck(ctx)
	if !ok {
		return unknownCheckItem("password_auth_enabled", reason)
	}
	usable := s.hasUsablePublicKeys(ctx)
	val := yesNo(vals.PasswordAuthentication)
	evidence := "PasswordAuthentication=" + val
	if usable {
		evidence += "，已检测到可用公钥"
	} else {
		evidence += "，未检测到可用公钥"
	}
	item.Evidence = evidence
	if vals.PasswordAuthentication {
		item.Status = CheckStatusRisk
		item.Suggestion = "如已配置可用公钥，建议关闭密码登录（PasswordAuthentication no）"
	} else {
		item.Status = CheckStatusPass
		item.Suggestion = "保持"
	}
	return item
}

func (s *Service) checkPermitEmptyPasswords(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("permit_empty_passwords")
	vals, ok, reason := s.sshValuesForCheck(ctx)
	if !ok {
		return unknownCheckItem("permit_empty_passwords", reason)
	}
	val := yesNo(vals.PermitEmptyPasswords)
	item.Evidence = "PermitEmptyPasswords=" + val
	if vals.PermitEmptyPasswords {
		item.Status = CheckStatusRisk
		item.Suggestion = "建议将 PermitEmptyPasswords 设为 no"
	} else {
		item.Status = CheckStatusPass
		item.Suggestion = "保持"
	}
	return item
}

func (s *Service) checkMaxAuthTries(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("max_auth_tries")
	vals, ok, reason := s.sshValuesForCheck(ctx)
	if !ok {
		return unknownCheckItem("max_auth_tries", reason)
	}
	item.Evidence = fmt.Sprintf("MaxAuthTries=%d", vals.MaxAuthTries)
	if vals.MaxAuthTries > 6 {
		item.Status = CheckStatusInfo
		item.Suggestion = "建议将 MaxAuthTries 调整为不超过 6"
	} else {
		item.Status = CheckStatusPass
		item.Suggestion = "保持"
	}
	return item
}

func (s *Service) checkSSHPort(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("ssh_port")
	vals, ok, reason := s.sshValuesForCheck(ctx)
	if !ok {
		return unknownCheckItem("ssh_port", reason)
	}
	item.Evidence = fmt.Sprintf("Port=%d", vals.Port)
	if vals.Port == 22 {
		item.Status = CheckStatusInfo
		item.Suggestion = "建议评估改为非默认端口以降低自动化扫描风险"
	} else {
		item.Status = CheckStatusPass
		item.Suggestion = "保持"
	}
	return item
}

// isExternalListenAddr 对外监听判定（非 loopback；非法地址从严视为对外）。
func isExternalListenAddr(addr string) bool {
	ip := net.ParseIP(addr)
	if ip == nil {
		return true
	}
	return !ip.IsLoopback()
}

func (s *Service) checkOpenPortsFirewall(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("open_ports_firewall")
	if s.firewall == nil {
		return unknownCheckItem("open_ports_firewall", "firewall_not_wired")
	}
	cmp, err := s.firewall.ListenPortComparison(ctx)
	if err != nil {
		return unknownCheckItem("open_ports_firewall", "firewall_query_failed")
	}
	if cmp.BackendType == "" || cmp.BackendType == "none" {
		item.Status = CheckStatusInfo
		item.Evidence = "未检测到防火墙后端"
		item.Suggestion = "建议启用 ufw 或 firewalld 以保护对外监听端口"
		return item
	}
	if !cmp.FirewallActive {
		item.Status = CheckStatusRisk
		item.Evidence = "防火墙未启用（" + cmp.BackendType + "）"
		item.Suggestion = "请启用防火墙并按需放行服务端口"
		return item
	}
	exposed := make([]string, 0)
	for _, it := range cmp.Items {
		if !isExternalListenAddr(it.Address) {
			continue
		}
		if !it.Allowed {
			exposed = append(exposed, fmt.Sprintf("%d/%s", it.Port, it.Protocol))
		}
	}
	if len(exposed) > 0 {
		item.Status = CheckStatusRisk
		item.Evidence = "存在未放行保护的对外监听端口：" + strings.Join(exposed, ", ")
		item.Suggestion = "请在防火墙模块放行必要端口或停止无关服务"
	} else {
		item.Status = CheckStatusPass
		item.Evidence = "对外监听端口均已受防火墙放行保护"
		item.Suggestion = "保持"
	}
	return item
}

func (s *Service) checkSecurityUpdates(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("security_updates")
	if s.pkg == nil {
		return unknownCheckItem("security_updates", "package_channel_not_wired")
	}
	ch := s.pkg.DetectSystemChannel()
	if !ch.Available {
		return unknownCheckItem("security_updates", "package_channel_unavailable")
	}
	items, err := s.pkg.ListUpgradable(ctx)
	if err != nil {
		return unknownCheckItem("security_updates", "package_query_failed")
	}
	list := s.buildSecurityUpdateList(ch.Family, items)
	n := len(list.SecurityUpdates)
	if n > 0 {
		item.Status = CheckStatusRisk
		item.Evidence = fmt.Sprintf("待更新安全补丁 %d 个", n)
		item.Suggestion = "请在安全更新页签查看并安装"
	} else {
		item.Status = CheckStatusPass
		item.Evidence = "没有待更新的安全补丁"
		item.Suggestion = "保持"
	}
	return item
}

func (s *Service) checkSELinuxAppArmor(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("selinux_apparmor")
	out, err := s.runCmd(ctx, 0, nil, "getenforce")
	if err == nil {
		switch strings.ToLower(strings.TrimSpace(out)) {
		case "enforcing":
			item.Status = CheckStatusPass
			item.Evidence = "SELinux 状态：Enforcing"
			item.Suggestion = "保持"
			return item
		case "permissive":
			item.Status = CheckStatusInfo
			item.Evidence = "SELinux 状态：Permissive"
			item.Suggestion = "建议将 SELinux 切换为 Enforcing"
			return item
		case "disabled":
			enabled, known := s.apparmorEnabled()
			switch {
			case !known:
				return unknownCheckItem("selinux_apparmor", "selinux_apparmor_unavailable")
			case enabled:
				item.Status = CheckStatusPass
				item.Evidence = "SELinux Disabled，AppArmor 已启用"
				item.Suggestion = "保持"
				return item
			default:
				item.Status = CheckStatusRisk
				item.Evidence = "SELinux 与 AppArmor 均未启用"
				item.Suggestion = "建议启用 SELinux 或 AppArmor 之一"
				return item
			}
		default:
			return unknownCheckItem("selinux_apparmor", "unrecognized_getenforce_output")
		}
	}
	// getenforce 不可用（如 Debian/Ubuntu）：回退 AppArmor 状态。
	enabled, known := s.apparmorEnabled()
	if !known {
		return unknownCheckItem("selinux_apparmor", "selinux_apparmor_unavailable")
	}
	if enabled {
		item.Status = CheckStatusPass
		item.Evidence = "AppArmor 已启用"
		item.Suggestion = "保持"
	} else {
		item.Status = CheckStatusRisk
		item.Evidence = "AppArmor 未启用"
		item.Suggestion = "建议启用 AppArmor"
	}
	return item
}

// apparmorEnabled 读取 /sys/module/apparmor/parameters/enabled（Y/N）。
func (s *Service) apparmorEnabled() (enabled bool, known bool) {
	data, err := s.fs.ReadFile("/sys/module/apparmor/parameters/enabled")
	if err != nil {
		return false, false
	}
	switch strings.ToUpper(strings.TrimSpace(string(data))) {
	case "Y", "1":
		return true, true
	case "N", "0":
		return false, true
	}
	return false, false
}

func (s *Service) checkFail2banStatus(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("fail2ban_status")
	if !s.fail2banInstalled(ctx) {
		item.Fixable = false
		item.FixAction = nil
		item.Status = CheckStatusRisk
		item.Evidence = "fail2ban 未安装"
		item.Suggestion = "可通过登录防护页签安装 fail2ban 并启用 sshd jail"
		return item
	}
	fa := checkFixableIDs["fail2ban_status"]
	item.Fixable = true
	item.FixAction = &fa
	content, exists, err := s.readWhitelistedRegular(Fail2banJailFile)
	if err != nil {
		return unknownCheckItem("fail2ban_status", "jail_file_unreadable")
	}
	jailEnabled := fail2banDefaultParams.Enabled
	if exists {
		parsed, perr := parseJailParamsFile(string(content))
		if perr != nil {
			return unknownCheckItem("fail2ban_status", "jail_file_corrupt")
		}
		jailEnabled = parsed.Enabled
	}
	unit := s.fail2banUnitStatus(ctx)
	active := unit.ActiveState != nil && *unit.ActiveState == "active"
	switch {
	case active && jailEnabled:
		item.Status = CheckStatusPass
		item.Evidence = "fail2ban 运行中且 sshd jail 已启用"
		item.Suggestion = "保持"
	case !active && !jailEnabled:
		item.Status = CheckStatusRisk
		item.Evidence = "fail2ban 服务未运行且 sshd jail 未启用"
		item.Suggestion = "启用 sshd jail 并启动 fail2ban 服务"
	case !active:
		item.Status = CheckStatusRisk
		item.Evidence = "fail2ban 服务未运行"
		item.Suggestion = "启动 fail2ban 服务"
	default:
		item.Status = CheckStatusRisk
		item.Evidence = "sshd jail 未启用"
		item.Suggestion = "启用 sshd jail"
	}
	return item
}

func (s *Service) checkAuthorizedKeysPermission(ctx context.Context) SecurityCheckItem {
	item := checkItemBase("authorized_keys_permission")
	users, err := s.readPasswd()
	if err != nil {
		return unknownCheckItem("authorized_keys_permission", "passwd_unreadable")
	}
	issues := make([]string, 0)
	readFailed := false
	for _, u := range users {
		if !manageableUID(u.UID) {
			continue
		}
		st := s.inspectUserKeys(u)
		if st.errReason == "read_failed" {
			readFailed = true
			continue
		}
		if !st.dirExists && !st.fileExists {
			continue
		}
		if st.errReason == "symlink_blocked" || st.errReason == "path_escape" || st.errReason == "invalid_home" {
			issues = append(issues, u.Name+"：公钥路径为符号链接或越界")
			continue
		}
		if st.errReason == "file_too_large" || st.errReason == "not_regular" || st.errReason == "not_directory" {
			issues = append(issues, u.Name+"："+st.errText)
			continue
		}
		if st.dirExists {
			if st.dirMode != 0o700 {
				issues = append(issues, fmt.Sprintf("%s：.ssh 权限 %s（应为 700）", u.Name, modeString(st.dirMode)))
			}
			if !st.dirOwnerOK {
				issues = append(issues, u.Name+"：.ssh 属主不符")
			}
		}
		if st.fileExists {
			if st.fileMode != 0o600 {
				issues = append(issues, fmt.Sprintf("%s：authorized_keys 权限 %s（应为 600）", u.Name, modeString(st.fileMode)))
			}
			if !st.fileOwnerOK {
				issues = append(issues, u.Name+"：authorized_keys 属主不符")
			}
		}
	}
	if len(issues) > 0 {
		item.Status = CheckStatusRisk
		item.Evidence = strings.Join(issues, "；")
		item.Suggestion = "使用「修复权限」修正 .ssh 700 / authorized_keys 600 与属主（符号链接需人工处理）"
		return item
	}
	if readFailed {
		return unknownCheckItem("authorized_keys_permission", "authorized_keys_unreadable")
	}
	item.Status = CheckStatusPass
	item.Evidence = "公钥目录与文件权限均合规（或未配置公钥）"
	item.Suggestion = "保持"
	return item
}

// CheckScan GET /security/check/scan（FR-15）：12 项实时只读扫描。
func (s *Service) CheckScan(ctx context.Context) (*SecurityCheckScanData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	return s.runScan(ctx), nil
}

// checkFixScopes 返回巡检项对应写互斥作用域。
func checkFixScopes(items []string) []string {
	scopes := make([]string, 0, len(items))
	for _, id := range items {
		switch id {
		case "root_ssh_login", "password_auth_enabled", "permit_empty_passwords":
			scopes = append(scopes, LockScopeSSH)
		case "fail2ban_status":
			scopes = append(scopes, LockScopeFail2ban)
		case "authorized_keys_permission":
			scopes = append(scopes, LockScopeSSHKey)
		}
	}
	return scopes
}

// checkFixRiskMessage 返回每个可修复项的确认风险文案（中/英）。
func checkFixRiskMessage(id string) (string, string) {
	switch id {
	case "root_ssh_login":
		return "将把 PermitRootLogin 设置为 prohibit-password（仅允许密钥登录 root）",
			"PermitRootLogin will be set to prohibit-password (key-only root login)"
	case "password_auth_enabled":
		return "将关闭 SSH 密码登录（PasswordAuthentication=no）", "SSH password login will be disabled (PasswordAuthentication=no)"
	case "permit_empty_passwords":
		return "将禁止 SSH 空口令登录（PermitEmptyPasswords=no）", "SSH empty-password login will be disabled (PermitEmptyPasswords=no)"
	case "fail2ban_status":
		return "将启用 sshd jail 并确保 fail2ban 服务运行", "The sshd jail will be enabled and fail2ban will be started if needed"
	case "authorized_keys_permission":
		return "将修正可管理用户的 .ssh（700）与 authorized_keys（600）权限与属主",
			"Permissions and ownership of .ssh (700) and authorized_keys (600) will be fixed for manageable users"
	}
	return "将执行所选修复项", "The selected check item will be fixed"
}

// rolledBackOf 判断错误是否代表「已自动回滚」（SEC_007/008/009）。
func rolledBackOf(err error) bool {
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		return false
	}
	switch ec.Symbol() {
	case errcode.ErrSecValidationFailedRolledBack.Symbol(),
		errcode.ErrSecReloadFailedRolledBack.Symbol(),
		errcode.ErrSecNotEffectiveRolledBack.Symbol():
		return true
	}
	return false
}

// errorMessageOf 提取用户可读错误消息（errcode 取中文固定文案，否则清理截断）。
func errorMessageOf(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Message()
	}
	return sanitizeText(err.Error(), 200)
}

// CheckFix POST /security/check/fix（FR-16）：可修复项一键修复 + 自动复扫。
func (s *Service) CheckFix(ctx context.Context, actor *authsvc.Identity, req CheckFixRequest) (*CheckFixResult, error) {
	if len(req.Items) == 0 {
		return nil, invalidParam(fieldErr("items", "items 不能为空", "items must not be empty"))
	}
	validIDs := make(map[string]bool, len(CheckIDs))
	for _, id := range CheckIDs {
		validIDs[id] = true
	}
	deduped := make([]string, 0, len(req.Items))
	seen := make(map[string]bool, len(req.Items))
	var fieldErrs []errcode.FieldError
	for _, raw := range req.Items {
		id := strings.TrimSpace(raw)
		if !validIDs[id] {
			fieldErrs = append(fieldErrs, fieldErr("items", "未知巡检项："+raw, "unknown check item: "+raw))
			continue
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		deduped = append(deduped, id)
	}
	if len(fieldErrs) > 0 {
		return nil, invalidParam(fieldErrs...)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	preScan := s.runScan(ctx)
	itemByID := make(map[string]SecurityCheckItem, len(preScan.Items))
	for _, it := range preScan.Items {
		itemByID[it.ID] = it
	}
	// 请求项校验：任一项不在可修复集合或当前 fixable=false → SEC_035（整体拒绝）。
	invalidItems := make([]map[string]any, 0)
	var invalidFields []errcode.FieldError
	for _, id := range deduped {
		it := itemByID[id]
		_, inFixable := checkFixableIDs[id]
		switch {
		case !inFixable || !it.Fixable:
			invalidItems = append(invalidItems, map[string]any{"id": id, "reason": "not_fixable"})
			invalidFields = append(invalidFields, fieldErr("items", "该巡检项当前不可修复："+id, "check item is not fixable now: "+id))
		case it.Status == CheckStatusUnknown:
			invalidItems = append(invalidItems, map[string]any{"id": id, "reason": "unknown"})
			invalidFields = append(invalidFields, fieldErr("items", "该巡检项当前状态未知，无法修复："+id, "check item status is unknown and cannot be fixed: "+id))
		}
	}
	if len(invalidItems) > 0 {
		return nil, errcode.ErrSecCheckItemNotFixable.WithData(map[string]any{
			"items": invalidItems, "fields": invalidFields,
		})
	}
	// 强确认（含 password_auth_enabled 且无可用公钥需 acknowledgeNoKeys）。
	risks := make([]map[string]any, 0, len(deduped))
	for _, id := range deduped {
		zh, en := checkFixRiskMessage(id)
		risks = append(risks, riskItem("check_fix:"+id, zh, en))
	}
	needNoKeysAck := false
	if seen["password_auth_enabled"] && !s.hasUsablePublicKeys(ctx) && !req.AcknowledgeNoKeys {
		needNoKeysAck = true
	}
	if !req.ConfirmDanger || needNoKeysAck {
		return nil, confirmError(risks, needNoKeysAck, false)
	}
	// 写互斥（按项获取对应作用域；冲突 SEC_003）。
	unlock, lerr := s.lockScopes(checkFixScopes(deduped))
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	results := make([]CheckFixItemResult, 0, len(deduped))
	for _, id := range deduped {
		results = append(results, s.executeCheckFix(ctx, actor, id, itemByID[id], req.AcknowledgeNoKeys))
	}
	// 完成后自动复扫并随响应返回最新 scan。
	postScan := s.runScan(ctx)
	detailResults := make([]map[string]any, 0, len(results))
	counts := map[string]int{}
	for _, r := range results {
		detailResults = append(detailResults, map[string]any{"id": r.ID, "result": r.Result, "rolledBack": r.RolledBack})
		counts[r.Result]++
	}
	s.recordAudit(ctx, actor, AuditActionSecurityCheckFixed, ObjectTypeSecurityCheck, "batch", map[string]any{
		"results": detailResults, "succeededCount": counts[FixResultSucceeded],
		"failedCount": counts[FixResultFailed], "skippedCount": counts[FixResultSkipped],
		"manualCount": counts[FixResultManual],
	}, "success")
	return &CheckFixResult{Results: results, Scan: *postScan}, nil
}

// executeCheckFix 逐项执行修复（单项失败/回滚不阻断其他项，I-24）。
func (s *Service) executeCheckFix(ctx context.Context, actor *authsvc.Identity, id string, pre SecurityCheckItem, acknowledgeNoKeys bool) CheckFixItemResult {
	fail := func(err error) CheckFixItemResult {
		return CheckFixItemResult{ID: id, Result: FixResultFailed, Message: errorMessageOf(err), RolledBack: rolledBackOf(err)}
	}
	switch id {
	case "root_ssh_login":
		if pre.Status == CheckStatusPass {
			return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
		}
		ch, verr := parseSshChanges(json.RawMessage(`{"permitRootLogin":"prohibit-password"}`))
		if verr != nil {
			return fail(verr)
		}
		res, err := s.sshUpdate(ctx, actor, ch, sshUpdateOpts{SkipConfirm: true, AcknowledgeNoKeys: acknowledgeNoKeys, LockHeld: true, SuppressAudit: true})
		if err != nil {
			return fail(err)
		}
		if !res.Changed {
			return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
		}
		return CheckFixItemResult{ID: id, Result: FixResultSucceeded, Message: "已将 PermitRootLogin 设置为 prohibit-password"}
	case "password_auth_enabled":
		if pre.Status == CheckStatusPass {
			return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
		}
		ch, verr := parseSshChanges(json.RawMessage(`{"passwordAuthentication":false}`))
		if verr != nil {
			return fail(verr)
		}
		res, err := s.sshUpdate(ctx, actor, ch, sshUpdateOpts{SkipConfirm: true, AcknowledgeNoKeys: acknowledgeNoKeys, LockHeld: true, SuppressAudit: true})
		if err != nil {
			return fail(err)
		}
		if !res.Changed {
			return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
		}
		return CheckFixItemResult{ID: id, Result: FixResultSucceeded, Message: "已关闭 SSH 密码登录（PasswordAuthentication=no）"}
	case "permit_empty_passwords":
		if pre.Status == CheckStatusPass {
			return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
		}
		ch, verr := parseSshChanges(json.RawMessage(`{"permitEmptyPasswords":false}`))
		if verr != nil {
			return fail(verr)
		}
		res, err := s.sshUpdate(ctx, actor, ch, sshUpdateOpts{SkipConfirm: true, AcknowledgeNoKeys: acknowledgeNoKeys, LockHeld: true, SuppressAudit: true})
		if err != nil {
			return fail(err)
		}
		if !res.Changed {
			return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
		}
		return CheckFixItemResult{ID: id, Result: FixResultSucceeded, Message: "已禁止 SSH 空口令登录（PermitEmptyPasswords=no）"}
	case "fail2ban_status":
		return s.executeFail2banStatusFix(ctx, actor, pre)
	case "authorized_keys_permission":
		if pre.Status == CheckStatusPass {
			return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
		}
		res, err := s.fixKeyPermissions(ctx, actor, "", true, true, true, true)
		if err != nil {
			return fail(err)
		}
		if res.Changed {
			return CheckFixItemResult{ID: id, Result: FixResultSucceeded, Message: fmt.Sprintf("已修正 %d 个用户的公钥目录/文件权限", len(res.Fixed))}
		}
		if len(res.Skipped) > 0 {
			return CheckFixItemResult{ID: id, Result: FixResultManual, Message: "存在符号链接或异常路径，需人工处理"}
		}
		return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
	}
	return CheckFixItemResult{ID: id, Result: FixResultFailed, Message: "不支持的修复项"}
}

// executeFail2banStatusFix 修复 fail2ban_status：确保 sshd jail 启用 + 服务启动。
func (s *Service) executeFail2banStatusFix(ctx context.Context, actor *authsvc.Identity, pre SecurityCheckItem) CheckFixItemResult {
	const id = "fail2ban_status"
	fail := func(err error) CheckFixItemResult {
		return CheckFixItemResult{ID: id, Result: FixResultFailed, Message: errorMessageOf(err), RolledBack: rolledBackOf(err)}
	}
	if pre.Status == CheckStatusPass {
		return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
	}
	if !s.fail2banInstalled(ctx) {
		return CheckFixItemResult{ID: id, Result: FixResultFailed, Message: "fail2ban 未安装，无法修复"}
	}
	// 读取当前 sshd jail enabled 状态（受管文件缺省 → 默认 false）。
	jailEnabled := fail2banDefaultParams.Enabled
	if content, exists, err := s.readWhitelistedRegular(Fail2banJailFile); err == nil && exists {
		if parsed, perr := parseJailParamsFile(string(content)); perr == nil {
			jailEnabled = parsed.Enabled
		}
	}
	changed := false
	if !jailEnabled {
		if _, err := s.jailUpdate(ctx, actor, json.RawMessage(`{"enabled":true}`), true, true, true, true); err != nil {
			return fail(err)
		}
		changed = true
	}
	unit := s.fail2banUnitStatus(ctx)
	active := unit.ActiveState != nil && *unit.ActiveState == "active"
	if !active {
		if s.sysd == nil {
			return CheckFixItemResult{ID: id, Result: FixResultFailed, Message: "systemd 通道未接入"}
		}
		if res, err := s.sysd.StartUnit(ctx, Fail2banUnit); err != nil || !res.Succeeded {
			return CheckFixItemResult{ID: id, Result: FixResultFailed, Message: "启动 fail2ban 服务失败"}
		}
		changed = true
	}
	if !changed {
		return CheckFixItemResult{ID: id, Result: FixResultSkipped, Message: "该项已通过，无需修复"}
	}
	return CheckFixItemResult{ID: id, Result: FixResultSucceeded, Message: "已启用 sshd jail 并确保 fail2ban 服务运行"}
}
