package serversecurity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/sysd"
	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// ssh.go 承载 SSH 安全防护（FR-03/FR-04）：sshd 环境与生效值读取、配置原文
// 只读、12 受管安全项结构化编辑（drop-in 优先 / 主配置受控块回退、备份→原子写
// →sshd -t 校验→失败回滚→reload→sshd -T 生效复核）、防锁死硬拒绝与风险计算。

// sshValues 是 12 个受管 SSH 安全项的规范化值。
type sshValues struct {
	Port                   int
	PermitRootLogin        string
	PasswordAuthentication bool
	PubkeyAuthentication   bool
	PermitEmptyPasswords   bool
	MaxAuthTries           int
	MaxSessions            int
	LoginGraceTime         int
	ClientAliveInterval    int
	ClientAliveCountMax    int
	AllowUsers             []string
	DenyUsers              []string
}

func (v sshValues) clone() sshValues {
	out := v
	out.AllowUsers = append([]string{}, v.AllowUsers...)
	out.DenyUsers = append([]string{}, v.DenyUsers...)
	return out
}

// sshChanges 是解析后的受管键变更集（仅记录请求显式提供的键）。
type sshChanges struct {
	present                map[string]bool
	port                   *int
	permitRootLogin        *string
	passwordAuthentication *bool
	pubkeyAuthentication   *bool
	permitEmptyPasswords   *bool
	maxAuthTries           *int
	maxSessions            *int
	loginGraceTime         *int
	clientAliveInterval    *int
	clientAliveCountMax    *int
	allowUsers             []string
	denyUsers              []string
}

// sshDirectiveToKey 是 sshd 指令名（小写）→ API 键映射。
var sshDirectiveToKey = map[string]string{
	"port":                   "port",
	"permitrootlogin":        "permitRootLogin",
	"passwordauthentication": "passwordAuthentication",
	"pubkeyauthentication":   "pubkeyAuthentication",
	"permitemptypasswords":   "permitEmptyPasswords",
	"maxauthtries":           "maxAuthTries",
	"maxsessions":            "maxSessions",
	"logingracetime":         "loginGraceTime",
	"clientaliveinterval":    "clientAliveInterval",
	"clientalivecountmax":    "clientAliveCountMax",
	"allowusers":             "allowUsers",
	"denyusers":              "denyUsers",
}

// sshUserPattern 是 allowUsers/denyUsers 单条目白名单模式。
var sshUserPattern = regexp.MustCompile(`^[A-Za-z0-9_.@*?-]+$`)

// sshVersionPattern 提取 sshd 版本号（OpenSSH_9.6p1）。
var sshVersionPattern = regexp.MustCompile(`OpenSSH_[A-Za-z0-9.]+`)

// parseSSHDVersion 从 `sshd -V`/`-v` 输出提取版本串。
func parseSSHDVersion(out string) string {
	return sshVersionPattern.FindString(out)
}

// sshValueString 返回受管键的 API 字符串表示（§4.2.1：布尔 yes/no、整数十进制、
// 列表单空格连接、空列表 ""）。
func sshValueString(v sshValues, key string) string {
	switch key {
	case "port":
		return strconv.Itoa(v.Port)
	case "permitRootLogin":
		return v.PermitRootLogin
	case "passwordAuthentication":
		return yesNo(v.PasswordAuthentication)
	case "pubkeyAuthentication":
		return yesNo(v.PubkeyAuthentication)
	case "permitEmptyPasswords":
		return yesNo(v.PermitEmptyPasswords)
	case "maxAuthTries":
		return strconv.Itoa(v.MaxAuthTries)
	case "maxSessions":
		return strconv.Itoa(v.MaxSessions)
	case "loginGraceTime":
		return strconv.Itoa(v.LoginGraceTime)
	case "clientAliveInterval":
		return strconv.Itoa(v.ClientAliveInterval)
	case "clientAliveCountMax":
		return strconv.Itoa(v.ClientAliveCountMax)
	case "allowUsers":
		return strings.Join(v.AllowUsers, " ")
	case "denyUsers":
		return strings.Join(v.DenyUsers, " ")
	}
	return ""
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// sshManagedItems 由规范化值 + 出现集合组装 12 项 managedItems（缺失按默认表回显）。
func sshManagedItems(v sshValues, present map[string]bool) []SshManagedItem {
	items := make([]SshManagedItem, 0, len(sshManagedKeys))
	for _, key := range sshManagedKeys {
		src := "default"
		if present[key] {
			src = "file"
		}
		items = append(items, SshManagedItem{
			Key: key, EffectiveValue: sshValueString(v, key), Source: src,
		})
	}
	return items
}

// parseYesNo 严格解析 sshd 布尔值（yes/no，大小写不敏感）。
func parseYesNo(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yes":
		return true, nil
	case "no":
		return false, nil
	}
	return false, fmt.Errorf("invalid boolean value %q", s)
}

// validPermitRootLogin 校验 ssh_permit_root_login 枚举值域。
func validPermitRootLogin(s string) bool {
	switch s {
	case PermitRootYes, PermitRootNo, PermitRootProhibitPassword, PermitRootForcedCommandsOnly:
		return true
	}
	return false
}

// assignSshValue 把 sshd 指令文本值写入规范化值（范围与校验规则与 API 一致）。
func assignSshValue(v *sshValues, key, raw string) error {
	raw = strings.TrimSpace(raw)
	switch key {
	case "port":
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid port %q", raw)
		}
		v.Port = n
	case "permitRootLogin":
		s := strings.ToLower(raw)
		if !validPermitRootLogin(s) {
			return fmt.Errorf("invalid permitRootLogin %q", raw)
		}
		v.PermitRootLogin = s
	case "passwordAuthentication":
		b, err := parseYesNo(raw)
		if err != nil {
			return err
		}
		v.PasswordAuthentication = b
	case "pubkeyAuthentication":
		b, err := parseYesNo(raw)
		if err != nil {
			return err
		}
		v.PubkeyAuthentication = b
	case "permitEmptyPasswords":
		b, err := parseYesNo(raw)
		if err != nil {
			return err
		}
		v.PermitEmptyPasswords = b
	case "maxAuthTries":
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 10 {
			return fmt.Errorf("invalid maxAuthTries %q", raw)
		}
		v.MaxAuthTries = n
	case "maxSessions":
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			return fmt.Errorf("invalid maxSessions %q", raw)
		}
		v.MaxSessions = n
	case "loginGraceTime":
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 600 {
			return fmt.Errorf("invalid loginGraceTime %q", raw)
		}
		v.LoginGraceTime = n
	case "clientAliveInterval":
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 3600 {
			return fmt.Errorf("invalid clientAliveInterval %q", raw)
		}
		v.ClientAliveInterval = n
	case "clientAliveCountMax":
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 100 {
			return fmt.Errorf("invalid clientAliveCountMax %q", raw)
		}
		v.ClientAliveCountMax = n
	case "allowUsers":
		v.AllowUsers = strings.Fields(raw)
	case "denyUsers":
		v.DenyUsers = strings.Fields(raw)
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	return nil
}

// parseSshdTOutput 解析 `sshd -T` 输出（key value 行）→ 生效值 + 出现键集合。
func parseSshdTOutput(out string) (sshValues, map[string]bool, error) {
	v := sshDefaults.clone()
	present := make(map[string]bool, len(sshManagedKeys))
	var allowVals, denyVals []string
	for _, rawLine := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key, ok := sshDirectiveToKey[strings.ToLower(fields[0])]
		if !ok {
			continue
		}
		present[key] = true
		switch key {
		case "allowUsers":
			allowVals = append(allowVals, fields[1:]...)
		case "denyUsers":
			denyVals = append(denyVals, fields[1:]...)
		default:
			if err := assignSshValue(&v, key, fields[1]); err != nil {
				return sshValues{}, nil, fmt.Errorf("sshd -T %s: %w", key, err)
			}
		}
	}
	if present["allowUsers"] {
		v.AllowUsers = allowVals
		if v.AllowUsers == nil {
			v.AllowUsers = []string{}
		}
	}
	if present["denyUsers"] {
		v.DenyUsers = denyVals
		if v.DenyUsers == nil {
			v.DenyUsers = []string{}
		}
	}
	return v, present, nil
}

// parseSshDirectivesInto 解析受管配置文件中的受管指令到给定基线（未知指令/注释忽略）。
func parseSshDirectivesInto(v *sshValues, content string) error {
	for _, rawLine := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key, ok := sshDirectiveToKey[strings.ToLower(fields[0])]
		if !ok {
			continue
		}
		rawVal := strings.Join(fields[1:], " ")
		if err := assignSshValue(v, key, rawVal); err != nil {
			return err
		}
	}
	return nil
}

// renderSshDirectiveLine 渲染单条受管指令行。
func renderSshDirectiveLine(v sshValues, key string) string {
	return sshDirectiveOf[key] + " " + sshValueString(v, key)
}

// renderSshDropIn 渲染 drop-in 文件（仅渲染 present 键；空列表省略）。
func renderSshDropIn(v sshValues, present map[string]bool) string {
	lines := make([]string, 0, len(sshManagedKeys))
	for _, key := range sshManagedKeys {
		if !present[key] {
			continue
		}
		if (key == "allowUsers" || key == "denyUsers") && len(listOf(v, key)) == 0 {
			continue
		}
		lines = append(lines, renderSshDirectiveLine(v, key))
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func listOf(v sshValues, key string) []string {
	if key == "allowUsers" {
		return v.AllowUsers
	}
	return v.DenyUsers
}

// renderSshBlockLines 渲染主配置受控块（全部受管键当前目标值；空列表省略）。
func renderSshBlockLines(v sshValues) []string {
	lines := make([]string, 0, len(sshManagedKeys)+2)
	lines = append(lines, SshManagedBegin)
	for _, key := range sshManagedKeys {
		if (key == "allowUsers" || key == "denyUsers") && len(listOf(v, key)) == 0 {
			continue
		}
		lines = append(lines, renderSshDirectiveLine(v, key))
	}
	lines = append(lines, SshManagedEnd)
	return lines
}

// parseMainManagedBlock 定位主配置受控块：返回块内行、是否存在、是否损坏
// （多个 begin/end、不配对或顺序颠倒 → 损坏）。
func parseMainManagedBlock(content string) (blockLines []string, has bool, corrupt bool) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	begins, ends := 0, 0
	beginIdx, endIdx := -1, -1
	for i, line := range lines {
		switch strings.TrimSpace(line) {
		case SshManagedBegin:
			begins++
			beginIdx = i
		case SshManagedEnd:
			ends++
			endIdx = i
		}
	}
	if begins == 0 && ends == 0 {
		return nil, false, false
	}
	if begins != 1 || ends != 1 || endIdx < beginIdx {
		return nil, true, true
	}
	return lines[beginIdx+1 : endIdx], true, false
}

// renderMainWithManagedBlock 把受控块替换/追加到主配置原文（保留其余行与注释原样）。
func renderMainWithManagedBlock(orig string, v sshValues) string {
	normalized := strings.ReplaceAll(orig, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	// 去掉文件末尾空串（Split 产生的尾空行），统一重建。
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	block := renderSshBlockLines(v)
	beginIdx, endIdx := -1, -1
	for i, line := range lines {
		switch strings.TrimSpace(line) {
		case SshManagedBegin:
			beginIdx = i
		case SshManagedEnd:
			endIdx = i
		}
	}
	if beginIdx >= 0 && endIdx > beginIdx {
		out := make([]string, 0, len(lines)+len(block))
		out = append(out, lines[:beginIdx]...)
		out = append(out, block...)
		out = append(out, lines[endIdx+1:]...)
		return strings.Join(out, "\n") + "\n"
	}
	out := append([]string{}, lines...)
	if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
		out = append(out, "")
	}
	out = append(out, block...)
	return strings.Join(out, "\n") + "\n"
}

// applySshChanges 把变更集叠加到当前值上（全量目标值）。
func applySshChanges(cur sshValues, ch *sshChanges) sshValues {
	out := cur.clone()
	if ch.present["port"] && ch.port != nil {
		out.Port = *ch.port
	}
	if ch.present["permitRootLogin"] && ch.permitRootLogin != nil {
		out.PermitRootLogin = *ch.permitRootLogin
	}
	if ch.present["passwordAuthentication"] && ch.passwordAuthentication != nil {
		out.PasswordAuthentication = *ch.passwordAuthentication
	}
	if ch.present["pubkeyAuthentication"] && ch.pubkeyAuthentication != nil {
		out.PubkeyAuthentication = *ch.pubkeyAuthentication
	}
	if ch.present["permitEmptyPasswords"] && ch.permitEmptyPasswords != nil {
		out.PermitEmptyPasswords = *ch.permitEmptyPasswords
	}
	if ch.present["maxAuthTries"] && ch.maxAuthTries != nil {
		out.MaxAuthTries = *ch.maxAuthTries
	}
	if ch.present["maxSessions"] && ch.maxSessions != nil {
		out.MaxSessions = *ch.maxSessions
	}
	if ch.present["loginGraceTime"] && ch.loginGraceTime != nil {
		out.LoginGraceTime = *ch.loginGraceTime
	}
	if ch.present["clientAliveInterval"] && ch.clientAliveInterval != nil {
		out.ClientAliveInterval = *ch.clientAliveInterval
	}
	if ch.present["clientAliveCountMax"] && ch.clientAliveCountMax != nil {
		out.ClientAliveCountMax = *ch.clientAliveCountMax
	}
	if ch.present["allowUsers"] {
		out.AllowUsers = append([]string{}, ch.allowUsers...)
	}
	if ch.present["denyUsers"] {
		out.DenyUsers = append([]string{}, ch.denyUsers...)
	}
	return out
}

// applySshChangesPartial 叠加变更并维护文件键出现集合（drop-in 只写显式受管键；
// 列表置空时清除对应键）。
func applySshChangesPartial(base sshValues, present map[string]bool, ch *sshChanges) (sshValues, map[string]bool) {
	out := applySshChanges(base, ch)
	next := make(map[string]bool, len(present)+len(ch.present))
	for k, v := range present {
		next[k] = v
	}
	for key := range ch.present {
		switch key {
		case "allowUsers":
			next[key] = len(out.AllowUsers) > 0
		case "denyUsers":
			next[key] = len(out.DenyUsers) > 0
		default:
			next[key] = true
		}
	}
	return out, next
}

// sshChangedKeys 返回合并目标值与当前生效值不同的受管键（规范顺序）。
func sshChangedKeys(cur, target sshValues) []string {
	out := make([]string, 0)
	for _, key := range sshManagedKeys {
		if sshValueString(cur, key) != sshValueString(target, key) {
			out = append(out, key)
		}
	}
	return out
}

// intersectUsers 返回两个用户清单的交集（保持 a 顺序）。
func intersectUsers(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	set := make(map[string]bool, len(b))
	for _, item := range b {
		set[item] = true
	}
	var out []string
	seen := make(map[string]bool)
	for _, item := range a {
		if set[item] && !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

// parseJSONIntStrict 严格读取 JSON 整数（拒绝字符串/浮点数/布尔）。
func parseJSONIntStrict(raw json.RawMessage) (int, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return 0, false
	}
	num, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseInt(num.String(), 10, 64)
	if err != nil {
		return 0, false
	}
	return int(n), true
}

// parseJSONBoolStrict 严格读取 JSON 布尔。
func parseJSONBoolStrict(raw json.RawMessage) (bool, bool) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

// parseJSONStringStrict 严格读取 JSON 字符串。
func parseJSONStringStrict(raw json.RawMessage) (string, bool) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// parseUserListForField 解析 allowUsers/denyUsers（数组或空白分隔字符串）。
func parseUserListForField(raw json.RawMessage, field string) ([]string, *errcode.FieldError) {
	trimmed := bytes.TrimSpace(raw)
	var items []string
	switch {
	case len(trimmed) > 0 && trimmed[0] == '[':
		if err := json.Unmarshal(trimmed, &items); err != nil {
			fe := fieldErr(field, "必须为字符串数组或空白分隔字符串", "must be an array of strings or a whitespace-separated string")
			return nil, &fe
		}
	case len(trimmed) > 0 && trimmed[0] == '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			fe := fieldErr(field, "必须为字符串数组或空白分隔字符串", "must be an array of strings or a whitespace-separated string")
			return nil, &fe
		}
		items = strings.Fields(s)
	default:
		fe := fieldErr(field, "必须为字符串数组或空白分隔字符串", "must be an array of strings or a whitespace-separated string")
		return nil, &fe
	}
	if len(items) > 64 {
		fe := fieldErr(field, "最多 64 项", "at most 64 entries")
		return nil, &fe
	}
	if items == nil {
		items = []string{}
	}
	for _, item := range items {
		if item == "" || len(item) > 128 || !sshUserPattern.MatchString(item) {
			fe := fieldErr(field, "包含非法条目（每项不超过 128 字符，仅允许字母数字与 _ . @ * ? -）",
				"contains an invalid entry (each up to 128 chars; letters, digits and _ . @ * ? - only)")
			return nil, &fe
		}
	}
	return items, nil
}

// parseSshChanges 严格解析 ssh/update 的 changes 对象（未知键/类型错/范围错 → SEC_001）。
func parseSshChanges(raw json.RawMessage) (*sshChanges, *errcode.Error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, invalidParam(fieldErr("changes", "changes 不能为空", "changes is required"))
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil, invalidParam(fieldErr("changes", "changes 必须为对象", "changes must be an object"))
	}
	if len(m) == 0 {
		return nil, invalidParam(fieldErr("changes", "changes 至少包含 1 个受管配置项", "changes must contain at least one managed key"))
	}
	ch := &sshChanges{present: make(map[string]bool, len(m))}
	var errs []errcode.FieldError
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		rawVal := m[key]
		field := "changes." + key
		switch key {
		case "port":
			n, ok := parseJSONIntStrict(rawVal)
			if !ok || n < 1 || n > 65535 {
				errs = append(errs, fieldErr(field, "须为 1~65535 的整数", "must be an integer between 1 and 65535"))
				continue
			}
			ch.port = &n
		case "permitRootLogin":
			s, ok := parseJSONStringStrict(rawVal)
			if !ok || !validPermitRootLogin(s) {
				errs = append(errs, fieldErr(field, "须为 yes / no / prohibit-password / forced-commands-only 之一",
					"must be one of yes / no / prohibit-password / forced-commands-only"))
				continue
			}
			ch.permitRootLogin = &s
		case "passwordAuthentication", "pubkeyAuthentication", "permitEmptyPasswords":
			b, ok := parseJSONBoolStrict(rawVal)
			if !ok {
				errs = append(errs, fieldErr(field, "须为布尔值", "must be a boolean"))
				continue
			}
			switch key {
			case "passwordAuthentication":
				ch.passwordAuthentication = &b
			case "pubkeyAuthentication":
				ch.pubkeyAuthentication = &b
			case "permitEmptyPasswords":
				ch.permitEmptyPasswords = &b
			}
		case "maxAuthTries":
			n, ok := parseJSONIntStrict(rawVal)
			if !ok || n < 1 || n > 10 {
				errs = append(errs, fieldErr(field, "须为 1~10 的整数", "must be an integer between 1 and 10"))
				continue
			}
			ch.maxAuthTries = &n
		case "maxSessions":
			n, ok := parseJSONIntStrict(rawVal)
			if !ok || n < 1 || n > 100 {
				errs = append(errs, fieldErr(field, "须为 1~100 的整数", "must be an integer between 1 and 100"))
				continue
			}
			ch.maxSessions = &n
		case "loginGraceTime":
			n, ok := parseJSONIntStrict(rawVal)
			if !ok || n < 0 || n > 600 {
				errs = append(errs, fieldErr(field, "须为 0~600 的整数（秒）", "must be an integer between 0 and 600 (seconds)"))
				continue
			}
			ch.loginGraceTime = &n
		case "clientAliveInterval":
			n, ok := parseJSONIntStrict(rawVal)
			if !ok || n < 0 || n > 3600 {
				errs = append(errs, fieldErr(field, "须为 0~3600 的整数（秒）", "must be an integer between 0 and 3600 (seconds)"))
				continue
			}
			ch.clientAliveInterval = &n
		case "clientAliveCountMax":
			n, ok := parseJSONIntStrict(rawVal)
			if !ok || n < 0 || n > 100 {
				errs = append(errs, fieldErr(field, "须为 0~100 的整数", "must be an integer between 0 and 100"))
				continue
			}
			ch.clientAliveCountMax = &n
		case "allowUsers", "denyUsers":
			items, fe := parseUserListForField(rawVal, field)
			if fe != nil {
				errs = append(errs, *fe)
				continue
			}
			if key == "allowUsers" {
				ch.allowUsers = items
			} else {
				ch.denyUsers = items
			}
		default:
			errs = append(errs, fieldErr(field, "未知的 SSH 配置项", "unknown SSH configuration option"))
			continue
		}
		ch.present[key] = true
	}
	if len(errs) > 0 {
		return nil, invalidParam(errs...)
	}
	return ch, nil
}

// ---------- Include 解析与白名单文件读取 ----------

// sshIncludeInfo 是主配置 Include 解析结论。
type sshIncludeInfo struct {
	Detected          bool
	DropInDirWritable bool
	Files             []string
}

// parseIncludePatterns 提取主配置中未注释的 Include 指令模式（相对路径解析到
// /etc/ssh 下；仅保留 /etc/ssh 白名单范围内的模式）。
func parseIncludePatterns(mainConfig string) []string {
	var patterns []string
	for _, rawLine := range strings.Split(strings.ReplaceAll(mainConfig, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "Include") {
			continue
		}
		for _, pat := range fields[1:] {
			if !strings.HasPrefix(pat, "/") {
				pat = path.Join("/etc/ssh", pat)
			}
			pat = path.Clean(pat)
			if pat == SshMainConfig || !strings.HasPrefix(pat, "/etc/ssh/") {
				continue
			}
			patterns = append(patterns, pat)
		}
	}
	return patterns
}

// globLogical 用 ReadDir + path.Match 在 FileSystem 抽象上执行逻辑路径 glob。
func (s *Service) globLogical(pattern string) []string {
	dir := path.Dir(pattern)
	base := path.Base(pattern)
	entries, err := s.fs.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]string, 0)
	for _, e := range entries {
		ok, merr := path.Match(base, e.Name)
		if merr != nil || !ok {
			continue
		}
		out = append(out, path.Join(dir, e.Name))
	}
	sort.Strings(out)
	return out
}

// coveragePatternsDropInDir 判定 Include 模式是否覆盖受管 drop-in 目录。
func coveragePatternsDropInDir(pattern string) bool {
	dir := path.Dir(pattern)
	base := path.Base(pattern)
	if dir != SshDropInDir {
		return false
	}
	return base == "*.conf" || base == "*"
}

// resolveSshInclude 解析 Include → 匹配文件清单 + dropInDirWritable + detected。
func (s *Service) resolveSshInclude(mainContent string) sshIncludeInfo {
	info := sshIncludeInfo{
		Files:             []string{},
		DropInDirWritable: s.fs.WritableDir(SshDropInDir),
	}
	patterns := parseIncludePatterns(mainContent)
	seen := make(map[string]bool)
	for _, pat := range patterns {
		if coveragePatternsDropInDir(pat) {
			info.Detected = true
		}
		for _, matched := range s.globLogical(pat) {
			if matched == SshMainConfig || !strings.HasPrefix(matched, "/etc/ssh/") {
				continue
			}
			if !seen[matched] {
				seen[matched] = true
				info.Files = append(info.Files, matched)
			}
		}
	}
	sort.Strings(info.Files)
	return info
}

// readWhitelistedRegular 读取白名单常规非符号链接文件（不存在 exists=false；
// 符号链接/非常规文件/读失败返回错误）。
func (s *Service) readWhitelistedRegular(logicalPath string) (content []byte, exists bool, err error) {
	meta, lerr := s.fs.Lstat(logicalPath)
	if lerr != nil {
		if errIsNotExist(lerr) {
			return nil, false, nil
		}
		return nil, false, lerr
	}
	if meta.IsSymlink || !meta.IsRegular {
		return nil, true, fmt.Errorf("not a regular file: %s", logicalPath)
	}
	data, rerr := s.fs.ReadFile(logicalPath)
	if rerr != nil {
		return nil, true, rerr
	}
	return data, true, nil
}

// strPtrOrNil 空串返回 nil，否则返回指针。
func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

// resolveUnit 依次尝试 unit 名（sshd.service → ssh.service），返回首个存在单元。
func (s *Service) resolveUnit(ctx context.Context, names ...string) (string, sysd.UnitDetail, bool) {
	if s.sysd == nil {
		return "", sysd.UnitDetail{}, false
	}
	for _, name := range names {
		d, err := s.sysd.GetUnit(ctx, name)
		if err == nil {
			return name, d, true
		}
		if errors.Is(err, sysd.ErrUnitNotFound) {
			continue
		}
		// 非「单元不存在」错误（通道不可用等）：如实降级为无单元信息。
		return "", sysd.UnitDetail{}, false
	}
	return "", sysd.UnitDetail{}, false
}

// ---------- GET /security/ssh/status ----------

// SshStatus GET /security/ssh/status（FR-03）：sshd 安装/版本/服务态 +
// Include 解析 + 12 受管项生效值/来源。
func (s *Service) SshStatus(ctx context.Context) (*SshStatusData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	data := &SshStatusData{
		DropInFile:   path.Join(SshDropInDir, SshDropInFile),
		ManagedItems: []SshManagedItem{},
		GeneratedAt:  s.now(),
	}
	data.Include.Files = []string{}

	mainContent, _, err := s.readWhitelistedRegular(SshMainConfig)
	if err != nil {
		return nil, secFileIO("main_config_unreadable", sanitizeText(err.Error(), 200))
	}
	inc := s.resolveSshInclude(string(mainContent))
	data.Include.Detected = inc.Detected
	data.Include.DropInDir = SshDropInDir
	data.Include.DropInDirWritable = inc.DropInDirWritable
	data.Include.Files = append([]string{}, inc.Files...)

	installed := s.lookPath("sshd")
	data.Sshd.Installed = installed
	if !installed {
		data.ManagedItems = sshManagedItems(sshDefaults, map[string]bool{})
		return data, nil
	}
	// 版本探测（`sshd -V` 失败回退 `-v`；版本解析失败为 null，不虚构）。
	if out, _ := s.runCmd(ctx, 5*time.Second, nil, "sshd", "-V"); true {
		if v := parseSSHDVersion(out); v != "" {
			data.Sshd.Version = &v
		}
	}
	if data.Sshd.Version == nil {
		if out, _ := s.runCmd(ctx, 5*time.Second, nil, "sshd", "-v"); true {
			if v := parseSSHDVersion(out); v != "" {
				data.Sshd.Version = &v
			}
		}
	}
	// 服务单元解析（sshd.service 优先，回退 ssh.service）。
	if unitName, unit, ok := s.resolveUnit(ctx, "sshd.service", "ssh.service"); ok {
		data.Sshd.UnitName = &unitName
		data.Sshd.ActiveState = strPtrOrNil(unit.ActiveState)
		data.Sshd.SubState = strPtrOrNil(unit.SubState)
		data.Sshd.EnabledState = strPtrOrNil(unit.EnabledState)
	}
	// sshd -T 生效值。
	out, terr := s.runCmd(ctx, 0, nil, "sshd", "-T")
	if terr != nil {
		return nil, secFileIO("sshd_t_failed", firstLineOf(out, terr.Error(), 200))
	}
	vals, present, perr := parseSshdTOutput(out)
	if perr != nil {
		return nil, secFileIO("sshd_t_failed", sanitizeText(perr.Error(), 200))
	}
	data.ManagedItems = sshManagedItems(vals, present)
	return data, nil
}

// ---------- GET /security/ssh/config ----------

// SshConfig GET /security/ssh/config（FR-03）：主配置与已包含 drop-in 原文只读
// （单文件 ≤131072 字节、总量 ≤262144 字节，超限截断并标注 truncated）。
func (s *Service) SshConfig(ctx context.Context) (*SshConfigData, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	mainContent, mainExists, err := s.readWhitelistedRegular(SshMainConfig)
	if err != nil {
		return nil, secFileIO("main_config_unreadable", sanitizeText(err.Error(), 200))
	}
	inc := s.resolveSshInclude(string(mainContent))
	paths := make([]struct {
		path string
		role string
	}, 0, 1+len(inc.Files))
	if mainExists {
		paths = append(paths, struct {
			path string
			role string
		}{SshMainConfig, "main"})
	}
	for _, f := range inc.Files {
		paths = append(paths, struct {
			path string
			role string
		}{f, "dropin"})
	}
	out := &SshConfigData{Files: make([]SshConfigFile, 0, len(paths)), GeneratedAt: s.now()}
	remaining := SshRawMaxTotalBytes
	for _, item := range paths {
		content, exists, rerr := s.readWhitelistedRegular(item.path)
		if rerr != nil {
			return nil, secFileIO("config_unreadable", sanitizeText(rerr.Error(), 200))
		}
		if !exists {
			continue
		}
		size := len(content)
		out.TotalSizeBytes += int64(size)
		truncated := false
		shown := content
		limit := SshRawMaxFileBytes
		if limit > remaining {
			limit = remaining
		}
		if limit < 0 {
			limit = 0
		}
		if len(shown) > limit {
			shown = shown[:limit]
			truncated = true
		}
		remaining -= len(shown)
		if truncated {
			// 保持 UTF-8 合法边界。
			shown = []byte(truncateUTF8Bytes(string(shown), len(shown)))
		}
		out.Files = append(out.Files, SshConfigFile{
			Path: item.path, Role: item.role, Content: string(shown),
			SizeBytes: int64(size), Truncated: truncated,
		})
	}
	return out, nil
}

// ---------- POST /security/ssh/update ----------

// sshUpdateOpts 是内部写回管线选项（巡检修复复用同一管线，外层已确认）。
type sshUpdateOpts struct {
	ConfirmDanger     bool
	AcknowledgeNoKeys bool
	SkipConfirm       bool
	LockHeld          bool
	SuppressAudit     bool
}

// SshUpdate POST /security/ssh/update（FR-04）。
func (s *Service) SshUpdate(ctx context.Context, actor *authsvc.Identity, req SshUpdateRequest) (*SshUpdateResult, error) {
	ch, verr := parseSshChanges(req.Changes)
	if verr != nil {
		return nil, verr
	}
	return s.sshUpdate(ctx, actor, ch, sshUpdateOpts{
		ConfirmDanger: req.ConfirmDanger, AcknowledgeNoKeys: req.AcknowledgeNoKeys,
	})
}

// sshUpdate 是 SSH 安全项写回管线：字段已解析 → 平台 → sshd 已装/单元 →
// 写互斥 → 读当前生效值合并 → 硬拒绝 → 幂等 → 风险/确认 → 备份 → 原子写 →
// sshd -t 校验（失败回滚 SEC_007）→ reload/restart（失败回滚 SEC_008）→
// sshd -T 生效复核（失败回滚 SEC_009）→ 状态确认 → 审计。
func (s *Service) sshUpdate(ctx context.Context, actor *authsvc.Identity, ch *sshChanges, opts sshUpdateOpts) (*SshUpdateResult, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if !s.lookPath("sshd") {
		return nil, errcode.ErrSecSshdNotInstalled
	}
	unitName, _, unitOK := s.resolveUnit(ctx, "sshd.service", "ssh.service")
	if !unitOK {
		return nil, errcode.ErrSecSshdNotInstalled
	}
	if !opts.LockHeld {
		unlock, lerr := s.lockScope(LockScopeSSH)
		if lerr != nil {
			return nil, lerr
		}
		defer unlock()
	}
	// 读取当前生效值。
	out, terr := s.runCmd(ctx, 0, nil, "sshd", "-T")
	if terr != nil {
		return nil, secFileIO("sshd_t_failed", firstLineOf(out, terr.Error(), 200))
	}
	cur, present, perr := parseSshdTOutput(out)
	if perr != nil {
		return nil, secFileIO("sshd_t_failed", sanitizeText(perr.Error(), 200))
	}
	target := applySshChanges(cur, ch)

	// allowUsers / denyUsers 同项冲突（SEC_001）。
	if conflict := intersectUsers(target.AllowUsers, target.DenyUsers); len(conflict) > 0 {
		return nil, invalidParam(fieldErr("changes.allowUsers",
			"allowUsers 与 denyUsers 不能包含同一用户："+strings.Join(conflict, ", "),
			"allowUsers and denyUsers must not share the same user: "+strings.Join(conflict, ", ")))
	}
	changedKeys := sshChangedKeys(cur, target)

	// 硬拒绝（不受 confirmDanger 绕过，I-10）。
	if !target.PasswordAuthentication && !target.PubkeyAuthentication {
		return nil, errcode.ErrSecSSHLockoutRefused
	}
	if ch.present["port"] && target.Port != cur.Port {
		if s.panelPort > 0 && int(target.Port) == int(s.panelPort) {
			return nil, errcode.ErrSecSSHPortConflict.WithData(map[string]any{"reason": "panel_port"})
		}
		if s.portInUse(ctx, target.Port) {
			return nil, errcode.ErrSecSSHPortConflict.WithData(map[string]any{"reason": "in_use"})
		}
	}
	// 幂等：合并目标与当前生效值完全相同 → changed=false（不写不重载不记审计）。
	if len(changedKeys) == 0 {
		return &SshUpdateResult{
			Changed: false, AppliedKeys: []string{}, BackupFile: nil, Reloaded: false,
			ServiceState: nil, EffectiveItems: sshManagedItems(cur, present),
		}, nil
	}
	// 风险计算与强确认。
	risks, needNoKeysAck := s.computeSshRisks(ctx, cur, target, changedKeys)
	if !opts.SkipConfirm && len(risks) > 0 {
		if !opts.ConfirmDanger || (needNoKeysAck && !opts.AcknowledgeNoKeys) {
			return nil, confirmError(risks, needNoKeysAck, false)
		}
	}

	// 目标文件与内容选择：drop-in 优先，主配置受控块回退。
	mainContent, mainExists, ferr := s.readWhitelistedRegular(SshMainConfig)
	if ferr != nil {
		return nil, secFileIO("main_config_unreadable", sanitizeText(ferr.Error(), 200))
	}
	inc := s.resolveSshInclude(string(mainContent))
	var targetPath, newContent string
	var origBytes []byte
	existFlag := false
	origMode := fs.FileMode(0o644)
	if inc.Detected && inc.DropInDirWritable {
		targetPath = path.Join(SshDropInDir, SshDropInFile)
		existing, exists, rerr := s.readWhitelistedRegular(targetPath)
		if rerr != nil {
			return nil, secFileIO("dropin_unreadable", sanitizeText(rerr.Error(), 200))
		}
		base := sshDefaults.clone()
		basePresent := map[string]bool{}
		if exists {
			if plerr := parseSshDirectivesInto(&base, string(existing)); plerr != nil {
				return nil, secFileIO("dropin_corrupt", sanitizeText(plerr.Error(), 200))
			}
			// 记录既有受管键出现集合（仅与受管键相关的行）。
			for _, rawLine := range strings.Split(strings.ReplaceAll(string(existing), "\r\n", "\n"), "\n") {
				fields := strings.Fields(strings.TrimSpace(rawLine))
				if len(fields) == 0 || strings.HasPrefix(strings.TrimSpace(rawLine), "#") {
					continue
				}
				if key, ok := sshDirectiveToKey[strings.ToLower(fields[0])]; ok {
					basePresent[key] = true
				}
			}
		}
		fileTarget, filePresent := applySshChangesPartial(base, basePresent, ch)
		newContent = renderSshDropIn(fileTarget, filePresent)
		origBytes = existing
		existFlag = exists
		if exists {
			if st, serr := s.fs.Stat(targetPath); serr == nil {
				origMode = st.Mode.Perm()
			}
		}
	} else {
		targetPath = SshMainConfig
		if !mainExists {
			return nil, secFileIO("main_config_missing", "")
		}
		blockLines, hasBlock, corrupt := parseMainManagedBlock(string(mainContent))
		if corrupt {
			return nil, secFileIO("managed_block_corrupt", "")
		}
		var base sshValues
		if hasBlock {
			base = sshDefaults.clone()
			if plerr := parseSshDirectivesInto(&base, strings.Join(blockLines, "\n")); plerr != nil {
				return nil, secFileIO("managed_block_corrupt", sanitizeText(plerr.Error(), 200))
			}
		} else {
			base = cur.clone()
		}
		fileTarget := applySshChanges(base, ch)
		newContent = renderMainWithManagedBlock(string(mainContent), fileTarget)
		origBytes = mainContent
		existFlag = true
		if st, serr := s.fs.Stat(targetPath); serr == nil {
			origMode = st.Mode.Perm()
		}
	}
	if origMode == 0 {
		origMode = 0o644
	}

	// 备份（I-08：备份失败不写入）。
	backupFile := ""
	if existFlag {
		bp, berr := s.backupFilePath("sshd", targetPath, origBytes)
		if berr != nil {
			return nil, secBackupFailed("ssh")
		}
		backupFile = bp
	}
	// 原子写（SEC_006）。
	if werr := s.fs.WriteFileAtomic(targetPath, []byte(newContent), origMode); werr != nil {
		return nil, secFileIO("write_failed", sanitizeText(werr.Error(), 200))
	}
	// 回滚辅助：恢复原文件（备份失败回滚 → SEC_010）。
	rollback := func() error {
		return s.restoreFile(targetPath, origBytes, existFlag, origMode)
	}
	// sshd -t 校验（SEC_007）。
	if tout, terr := s.runCmd(ctx, 0, nil, "sshd", "-t"); terr != nil {
		detail := firstLineOf(tout, terr.Error(), 200)
		if rerr := rollback(); rerr != nil {
			return nil, secRollbackFailed("ssh", sanitizeText(rerr.Error(), 200))
		}
		_, _ = s.runCmd(ctx, 0, nil, "sshd", "-t") // 尽力重试校验原配置
		return nil, secValidationRolledBack("ssh", detail)
	}
	// reload 优先 → 失败回退 restart（SEC_008）。
	reloaded := true
	if !s.reloadOrRestart(ctx, unitName) {
		if rerr := rollback(); rerr != nil {
			return nil, secRollbackFailed("ssh", sanitizeText(rerr.Error(), 200))
		}
		_ = s.reloadOrRestart(ctx, unitName) // 尽力重载原配置
		return nil, secReloadRolledBack("ssh")
	}
	// sshd -T 生效复核（SEC_009）。
	verifyOut, verr := s.runCmd(ctx, 0, nil, "sshd", "-T")
	verifyOK := false
	var verifyVals sshValues
	var verifyPresent map[string]bool
	if verr == nil {
		if vals, pres, perr := parseSshdTOutput(verifyOut); perr == nil {
			verifyVals, verifyPresent = vals, pres
			verifyOK = true
			for _, key := range changedKeys {
				if sshValueString(vals, key) != sshValueString(target, key) {
					verifyOK = false
					break
				}
			}
		}
	}
	if !verifyOK {
		if rerr := rollback(); rerr != nil {
			return nil, secRollbackFailed("ssh", sanitizeText(rerr.Error(), 200))
		}
		_ = s.reloadOrRestart(ctx, unitName)
		return nil, secNotEffectiveRolledBack("sshd_config")
	}
	// 服务状态确认（失败 serviceState=null，不虚构）。
	var serviceState *UnitStatus
	if st, oerr := s.sysd.GetUnit(ctx, unitName); oerr == nil {
		serviceState = unitStatusOf(unitName, st)
	}
	effectiveItems := sshManagedItems(verifyVals, verifyPresent)
	var backupPtr *string
	if backupFile != "" {
		bf := backupFile
		backupPtr = &bf
	}
	if !opts.SuppressAudit {
		s.recordAudit(ctx, actor, AuditActionSshdConfigUpdated, ObjectTypeSshdConfig, "sshd", map[string]any{
			"changedKeys": changedKeys, "appliedKeys": changedKeys, "backupFile": backupPtr,
			"reloaded": reloaded, "risksConfirmed": opts.ConfirmDanger,
		}, "success")
	}
	_ = reloaded
	return &SshUpdateResult{
		Changed: true, AppliedKeys: changedKeys, BackupFile: backupPtr,
		Reloaded: true, ServiceState: serviceState, EffectiveItems: effectiveItems,
	}, nil
}

// unitStatusOf 组装 UnitStatus（空状态字段为 null）。
func unitStatusOf(unitName string, d sysd.UnitDetail) *UnitStatus {
	u := &UnitStatus{
		UnitName:     unitName,
		ActiveState:  strPtrOrNil(d.ActiveState),
		SubState:     strPtrOrNil(d.SubState),
		EnabledState: strPtrOrNil(d.EnabledState),
	}
	if u.ActiveState == nil && u.SubState == nil && u.EnabledState == nil {
		return u
	}
	return u
}

// reloadOrRestart 优先 ReloadUnit，失败/不支持回退 RestartUnit；返回是否成功。
func (s *Service) reloadOrRestart(ctx context.Context, unitName string) bool {
	if s.sysd == nil {
		return false
	}
	if res, err := s.sysd.ReloadUnit(ctx, unitName); err == nil && res.Succeeded {
		return true
	}
	if res, err := s.sysd.RestartUnit(ctx, unitName); err == nil && res.Succeeded {
		return true
	}
	return false
}

// portInUse 检查目标端口是否被现有监听占用（只读；监听源未装配/读取失败按未占用）。
func (s *Service) portInUse(ctx context.Context, port int) bool {
	if s.listeners == nil {
		return false
	}
	list, err := s.listeners.List(ctx)
	if err != nil {
		return false
	}
	for _, lp := range list {
		if lp.Port == port && strings.HasPrefix(strings.ToLower(lp.Proto), "tcp") {
			return true
		}
	}
	return false
}

// computeSshRisks 计算合并后发生变化键的防锁死风险项（§4.2.1）。
func (s *Service) computeSshRisks(ctx context.Context, cur, target sshValues, changed []string) ([]map[string]any, bool) {
	set := make(map[string]bool, len(changed))
	for _, k := range changed {
		set[k] = true
	}
	risks := make([]map[string]any, 0)
	needNoKeysAck := false
	if set["port"] {
		risks = append(risks, riskItem("port_changed",
			fmt.Sprintf("SSH 端口将从 %d 改为 %d", cur.Port, target.Port),
			fmt.Sprintf("SSH port will change from %d to %d", cur.Port, target.Port)))
		allowed, known := s.firewallAllows(ctx, uint16(target.Port), "tcp")
		switch {
		case !known:
			risks = append(risks, riskItem("firewall_not_allowing_port",
				fmt.Sprintf("无法确认防火墙是否已放行 %d/tcp，变更后可能无法通过防火墙访问 SSH", target.Port),
				fmt.Sprintf("Cannot confirm whether the firewall allows %d/tcp; SSH may be unreachable after the change", target.Port)))
		case !allowed:
			risks = append(risks, riskItem("firewall_not_allowing_port",
				fmt.Sprintf("防火墙尚未放行 %d/tcp，变更后可能无法通过防火墙访问 SSH", target.Port),
				fmt.Sprintf("The firewall does not allow %d/tcp yet; SSH may be unreachable after the change", target.Port)))
		}
		if risk := s.selinuxPortRisk(ctx, target.Port); risk != nil {
			risks = append(risks, risk)
		}
		if sessions := s.activeLoginSessionCount(ctx); sessions > 0 {
			risks = append(risks, riskItemExtra("active_ssh_sessions",
				fmt.Sprintf("当前存在 %d 个活跃登录会话，修改后现有连接不会自动断开", sessions),
				fmt.Sprintf("%d active login sessions exist; existing connections will not be disconnected", sessions),
				map[string]any{"count": sessions}))
		}
	}
	if set["passwordAuthentication"] && !target.PasswordAuthentication {
		risks = append(risks, riskItem("disable_password_auth",
			"变更后将仅允许公钥登录", "Only public-key login will remain after the change"))
		if !s.hasUsablePublicKeys(ctx) {
			needNoKeysAck = true
			risks = append(risks, riskItem("no_usable_keys",
				"未检测到任何可用公钥，关闭密码登录后可能无法登录服务器",
				"No usable public key was detected; disabling password login may lock you out"))
		}
	}
	if set["pubkeyAuthentication"] && !target.PubkeyAuthentication {
		risks = append(risks, riskItem("disable_pubkey_auth",
			"变更后将关闭公钥登录", "Public-key login will be disabled after the change"))
	}
	if set["permitRootLogin"] {
		switch target.PermitRootLogin {
		case PermitRootNo, PermitRootProhibitPassword:
			risks = append(risks, riskItem("disable_root_login",
				fmt.Sprintf("变更后将限制 root 通过 SSH 登录（%s）", target.PermitRootLogin),
				fmt.Sprintf("root SSH login will be restricted after the change (%s)", target.PermitRootLogin)))
		case PermitRootYes:
			risks = append(risks, riskItem("enable_root_login",
				"变更后将允许 root 直接登录 SSH，存在暴力破解风险",
				"root will be allowed to log in via SSH directly, which is exposed to brute-force attacks"))
		}
	}
	if set["permitEmptyPasswords"] && target.PermitEmptyPasswords {
		risks = append(risks, riskItem("enable_empty_passwords",
			"变更后将允许空口令账号登录 SSH", "Empty-password accounts will be allowed to log in via SSH"))
	}
	return risks, needNoKeysAck
}

// firewallAllows 只读查询防火墙是否放行端口（调用失败按未知处理）。
func (s *Service) firewallAllows(ctx context.Context, port uint16, proto string) (allowed bool, known bool) {
	if s.firewall == nil {
		return false, false
	}
	res, err := s.firewall.PortAllowStatus(ctx, []AllowancePortCheck{{Port: port, Protocol: proto}})
	if err != nil || len(res) == 0 {
		return false, false
	}
	return res[0].Allowed, true
}

// selinuxPortRisk 检查 SELinux Enforcing 时端口是否标注 ssh_port_t（尽力而为）。
func (s *Service) selinuxPortRisk(ctx context.Context, port int) map[string]any {
	out, err := s.runCmd(ctx, 0, nil, "getenforce")
	if err != nil || !strings.EqualFold(strings.TrimSpace(out), "enforcing") {
		return nil
	}
	listOut, lerr := s.runCmd(ctx, 0, nil, "semanage", "port", "-l")
	if lerr != nil {
		return nil
	}
	if semanageHasSSHPort(listOut, port) {
		return nil
	}
	return riskItem("selinux_port_unlabeled",
		fmt.Sprintf("SELinux 为 Enforcing 且端口 %d 未标注 ssh_port_t，变更后 sshd 可能无法监听；可执行 semanage port -a -t ssh_port_t -p tcp %d 后重试", port, port),
		fmt.Sprintf("SELinux is Enforcing and port %d is not labeled ssh_port_t; sshd may fail to listen; run semanage port -a -t ssh_port_t -p tcp %d first", port, port))
}

// semanageHasSSHPort 解析 `semanage port -l` 输出中 ssh_port_t 的 tcp 端口清单。
func semanageHasSSHPort(out string, port int) bool {
	want := strconv.Itoa(port)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 3 || fields[0] != "ssh_port_t" || fields[1] != "tcp" {
			continue
		}
		joined := strings.Join(fields[2:], "")
		for _, part := range strings.Split(joined, ",") {
			if strings.TrimSpace(part) == want {
				return true
			}
		}
	}
	return false
}

// activeLoginSessionCount 读取当前登录会话数（who 尽力而为，失败返回 0）。
func (s *Service) activeLoginSessionCount(ctx context.Context) int {
	out, err := s.runCmd(ctx, 0, nil, "who")
	if err != nil {
		return 0
	}
	n := 0
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

// hasUsablePublicKeys 探测可管理用户（root + 普通登录用户）中是否存在可用公钥
// （探测失败按「无」从严，D-07）。
func (s *Service) hasUsablePublicKeys(ctx context.Context) bool {
	passwd, err := s.readPasswd()
	if err != nil {
		return false
	}
	for _, u := range passwd {
		if !manageableUID(u.UID) {
			continue
		}
		state := s.inspectUserKeys(u)
		if state.errReason != "" {
			continue
		}
		if len(state.keys) > 0 {
			return true
		}
	}
	return false
}
