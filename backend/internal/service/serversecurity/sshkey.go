package serversecurity

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// sshkey.go 承载 SSH 访问公钥管理（FR-05）：root + 普通登录用户
// authorized_keys 只读摘要（仅类型/SHA256 指纹/注释/行号，永不返回公钥原文、
// 永不接触私钥 I-11）、粘贴添加（类型白名单/拒绝 options 与证书/同指纹查重）、
// 按指纹删除、权限校验与修正（.ssh 700 / authorized_keys 600 / 属主）。

// sshKeyFingerprintPattern 是 SHA256 指纹格式（SHA256:<43 位 base64 无填充>）。
var sshKeyFingerprintPattern = regexp.MustCompile(`^SHA256:[A-Za-z0-9+/]{43}$`)

// sshKeyRecord 是 parsed authorized_keys 单条记录。
type sshKeyRecord struct {
	Type        string
	Fingerprint string
	Comment     string
	Line        int
	keyIndex    int
}

// userKeyState 是单用户公钥路径检查结论。
type userKeyState struct {
	user        passwdEntry
	sshDir      string
	authFile    string
	keys        []sshKeyRecord
	content     []byte
	perm        SshKeyPermission
	errReason   string
	errText     string
	dirExists   bool
	fileExists  bool
	dirMode     fs.FileMode
	fileMode    fs.FileMode
	dirOwnerOK  bool
	fileOwnerOK bool
}

// modeString 权限模式显示形（如 "700" / "600"）。
func modeString(m fs.FileMode) string {
	return fmt.Sprintf("%o", m.Perm())
}

// ownerMatches 属主校验（uid/gid 均匹配；无属主信息视为不匹配）。
func ownerMatches(meta FileMeta, uid, gid int) bool {
	if !meta.HasOwner {
		return false
	}
	return meta.OwnerUID == uid && meta.OwnerGID == gid
}

// validateHome 校验收管理用户家目录（白名单根 + 禁止越界路径）。
func validateHome(u passwdEntry) string {
	home := strings.TrimSpace(u.Home)
	if home == "" || !strings.HasPrefix(home, "/") {
		return ""
	}
	clean := path.Clean(home)
	if clean != home || clean == "/" {
		return ""
	}
	if u.UID == 0 {
		if clean != "/root" {
			return ""
		}
		return clean
	}
	protected := []string{"/etc", "/usr", "/bin", "/sbin", "/lib", "/lib64", "/boot", "/proc", "/sys",
		"/dev", "/run", "/var/log", "/var/run", "/var/lib", "/opt/dougong"}
	for _, p := range protected {
		if clean == p || strings.HasPrefix(clean, p+"/") {
			return ""
		}
	}
	return clean
}

// pathUnderHome 判断目标路径解析符号链接后是否仍在用户家目录之下。
func (s *Service) pathUnderHome(target, home, resolvedHome string) bool {
	if resolvedHome == "" {
		resolvedHome = home
	}
	base := resolvedHome
	// 目标可能尚不存在（添加场景）：解析最近的已存在父目录。
	probe := target
	if _, err := s.fs.Lstat(probe); err != nil {
		probe = path.Dir(probe)
		if _, derr := s.fs.Lstat(probe); derr != nil {
			probe = home
		}
	}
	resolved := probe
	if r, err := s.fs.EvalSymlinks(probe); err == nil && r != "" {
		resolved = r
	}
	if resolved == base {
		return false
	}
	return strings.HasPrefix(resolved, strings.TrimSuffix(base, "/")+"/")
}

// inspectUserKeys 检查用户 authorized_keys 路径安全、内容与权限状态（不修改系统）。
func (s *Service) inspectUserKeys(u passwdEntry) userKeyState {
	st := userKeyState{user: u, perm: SshKeyPermission{OwnerOK: true}}
	home := validateHome(u)
	if home == "" {
		st.perm.SymlinkBlocked = true
		st.errReason = "invalid_home"
		st.errText = "家目录不在白名单范围或路径非法"
		return st
	}
	st.sshDir = path.Join(home, ".ssh")
	st.authFile = path.Join(st.sshDir, "authorized_keys")
	resolvedHome := home
	if rh, err := s.fs.EvalSymlinks(home); err == nil && rh != "" {
		resolvedHome = rh
	}
	dirMeta, derr := s.fs.Lstat(st.sshDir)
	if derr != nil {
		if !errIsNotExist(derr) {
			st.errReason = "read_failed"
			st.errText = "读取 .ssh 目录失败"
			return st
		}
		// .ssh 不存在：无公钥，权限合规。
		st.perm.Compliant = true
		return st
	}
	st.dirExists = true
	st.perm.SshDirExists = true
	if dirMeta.IsSymlink {
		st.perm.SymlinkBlocked = true
		st.errReason = "symlink_blocked"
		st.errText = ".ssh 为符号链接，拒绝操作"
		return st
	}
	if !dirMeta.IsDir {
		st.errReason = "not_directory"
		st.errText = ".ssh 不是目录"
		return st
	}
	st.dirMode = dirMeta.Mode.Perm()
	ms := modeString(st.dirMode)
	st.perm.SshDirMode = &ms
	if !s.pathUnderHome(st.sshDir, home, resolvedHome) {
		st.perm.SymlinkBlocked = true
		st.errReason = "path_escape"
		st.errText = ".ssh 路径越出用户家目录"
		return st
	}
	st.dirOwnerOK = ownerMatches(dirMeta, u.UID, u.GID)
	fileMeta, ferr := s.fs.Lstat(st.authFile)
	if ferr != nil {
		if !errIsNotExist(ferr) {
			st.errReason = "read_failed"
			st.errText = "读取 authorized_keys 失败"
			return st
		}
		st.perm.AuthorizedKeysExists = false
		st.perm.OwnerOK = st.dirOwnerOK
		st.perm.Compliant = st.dirOwnerOK && st.dirMode == 0o700
		return st
	}
	st.fileExists = true
	st.perm.AuthorizedKeysExists = true
	if fileMeta.IsSymlink {
		st.perm.SymlinkBlocked = true
		st.errReason = "symlink_blocked"
		st.errText = "authorized_keys 为符号链接，拒绝操作"
		return st
	}
	if !fileMeta.IsRegular {
		st.errReason = "not_regular"
		st.errText = "authorized_keys 不是常规文件"
		return st
	}
	if fileMeta.Size > AuthorizedKeysMaxBytes {
		st.errReason = "file_too_large"
		st.errText = "authorized_keys 超过 1 MiB 上限"
		return st
	}
	st.fileMode = fileMeta.Mode.Perm()
	fm := modeString(st.fileMode)
	st.perm.AuthorizedKeysMode = &fm
	if !s.pathUnderHome(st.authFile, home, resolvedHome) {
		st.perm.SymlinkBlocked = true
		st.errReason = "path_escape"
		st.errText = "authorized_keys 路径越出用户家目录"
		return st
	}
	st.fileOwnerOK = ownerMatches(fileMeta, u.UID, u.GID)
	content, rerr := s.fs.ReadFile(st.authFile)
	if rerr != nil {
		st.errReason = "read_failed"
		st.errText = "读取 authorized_keys 失败"
		return st
	}
	st.content = content
	st.keys = parseAuthorizedKeysContent(string(content))
	st.perm.OwnerOK = st.dirOwnerOK && st.fileOwnerOK
	st.perm.Compliant = st.dirOwnerOK && st.fileOwnerOK && st.dirMode == 0o700 && st.fileMode == 0o600
	return st
}

// decodeBase64Flexible 解码 base64（容忍缺少填充）。
func decodeBase64Flexible(s string) ([]byte, error) {
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	if b, err := base64.StdEncoding.WithPadding(base64.NoPadding).DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

// blobKeyType 读取 SSH 公钥二进制格式中的算法名字段（uint32 长度 + 字符串）。
func blobKeyType(blob []byte) (string, bool) {
	if len(blob) < 4 {
		return "", false
	}
	n := binary.BigEndian.Uint32(blob[:4])
	if n == 0 || int(n) > len(blob)-4 {
		return "", false
	}
	return string(blob[4 : 4+int(n)]), true
}

// fingerprintOf 计算公钥 SHA256 指纹（SHA256:<base64 无填充>）。
func fingerprintOf(blob []byte) string {
	sum := sha256.Sum256(blob)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}

// truncateRunes 截断到不超过 max 个字符（UTF-8 码点）。
func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}

// parseAuthorizedKeysContent 解析 authorized_keys 内容（忽略空行/注释行与非法行；
// 支持带 options 的既有行以便只读展示与按指纹删除，但添加时拒绝 options）。
func parseAuthorizedKeysContent(content string) []sshKeyRecord {
	records := make([]sshKeyRecord, 0)
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		idx := -1
		for j, f := range fields {
			if sshKeyTypes[f] || strings.Contains(f, "-cert-v01@") {
				idx = j
				break
			}
		}
		if idx < 0 || idx+1 >= len(fields) {
			continue
		}
		ktype := fields[idx]
		if strings.Contains(ktype, "-cert-v01@") {
			continue // 证书条目不在普通公钥列表展示
		}
		blob, err := decodeBase64Flexible(fields[idx+1])
		if err != nil || len(blob) == 0 {
			continue
		}
		bt, ok := blobKeyType(blob)
		if !ok || bt != ktype {
			continue
		}
		comment := truncateRunes(strings.Join(fields[idx+2:], " "), 128)
		records = append(records, sshKeyRecord{
			Type: ktype, Fingerprint: fingerprintOf(blob), Comment: comment, Line: i + 1, keyIndex: idx,
		})
	}
	return records
}

// sshKeyInvalid SEC_014（data.reason）。
func sshKeyInvalid(reason string) *errcode.Error {
	return errcode.ErrSecSSHKeyInvalid.WithData(map[string]any{"reason": reason})
}

// sshKeyPathErr SEC_017（data.reason）。
func sshKeyPathErr(reason string) *errcode.Error {
	return errcode.ErrSecSSHKeyPathInvalid.WithData(map[string]any{"reason": reason})
}

// parsedPublicKey 是添加校验通过的公钥（不含原文回显）。
type parsedPublicKey struct {
	Type        string
	Fingerprint string
	Comment     string
	Normalized  string
}

// parsePublicKeyForAdd 校验粘贴的公钥（单行纯公钥 ≤4096 字符；拒绝 options/证书/
// ssh-dss/非白名单类型/格式非法；SEC_014 data.reason）。
func parsePublicKeyForAdd(raw string) (*parsedPublicKey, *errcode.Error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > 4096 {
		return nil, sshKeyInvalid("too_long")
	}
	if strings.ContainsAny(trimmed, "\r\n") {
		return nil, sshKeyInvalid("invalid_format")
	}
	fields := strings.Fields(trimmed)
	if len(fields) < 2 {
		return nil, sshKeyInvalid("invalid_format")
	}
	first := fields[0]
	if strings.Contains(first, "-cert-v01@") {
		return nil, sshKeyInvalid("cert_not_allowed")
	}
	if !sshKeyTypes[first] {
		switch {
		case first == "ssh-dss":
			return nil, sshKeyInvalid("unsupported_type")
		case strings.HasPrefix(first, "ssh-") || strings.HasPrefix(first, "ecdsa-") || strings.HasPrefix(first, "sk-"):
			return nil, sshKeyInvalid("unsupported_type")
		default:
			// 首个 token 非密钥类型：定位后续密钥类型，判定 options / 证书 / 不支持。
			found := ""
			for _, f := range fields[1:] {
				if sshKeyTypes[f] || strings.Contains(f, "-cert-v01@") ||
					strings.HasPrefix(f, "ssh-") || strings.HasPrefix(f, "ecdsa-") || strings.HasPrefix(f, "sk-") {
					found = f
					break
				}
			}
			if found == "" {
				return nil, sshKeyInvalid("invalid_format")
			}
			if strings.Contains(found, "-cert-v01@") {
				return nil, sshKeyInvalid("cert_not_allowed")
			}
			if sshKeyTypes[found] {
				return nil, sshKeyInvalid("options_not_allowed")
			}
			return nil, sshKeyInvalid("unsupported_type")
		}
	}
	blob, err := decodeBase64Flexible(fields[1])
	if err != nil || len(blob) == 0 {
		return nil, sshKeyInvalid("invalid_format")
	}
	bt, ok := blobKeyType(blob)
	if !ok || bt != first {
		return nil, sshKeyInvalid("invalid_format")
	}
	comment := truncateRunes(strings.Join(fields[2:], " "), 128)
	normalized := first + " " + fields[1]
	if comment != "" {
		normalized += " " + comment
	}
	return &parsedPublicKey{
		Type: first, Fingerprint: fingerprintOf(blob), Comment: comment, Normalized: normalized,
	}, nil
}

// SshKeyList GET /security/ssh-key/list（FR-05）。
func (s *Service) SshKeyList(ctx context.Context, userFilter string) (*SshKeyListData, error) {
	_ = ctx
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	userFilter = strings.TrimSpace(userFilter)
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	var targets []passwdEntry
	if userFilter != "" {
		if len(userFilter) > 64 || strings.ContainsAny(userFilter, ":\r\n\t ") {
			return nil, invalidParam(fieldErr("user", "user 含非法字符", "user contains invalid characters"))
		}
		u, ok := findUserByName(users, userFilter)
		if !ok {
			return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": userFilter})
		}
		if !manageableUID(u.UID) {
			return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": userFilter, "reason": "protected"})
		}
		targets = []passwdEntry{u}
	} else {
		for _, u := range users {
			if manageableUID(u.UID) {
				targets = append(targets, u)
			}
		}
		sort.Slice(targets, func(i, j int) bool {
			if targets[i].UID != targets[j].UID {
				return targets[i].UID < targets[j].UID
			}
			return targets[i].Name < targets[j].Name
		})
	}
	out := &SshKeyListData{Users: make([]SshKeyUser, 0, len(targets)), GeneratedAt: s.now()}
	for _, u := range targets {
		st := s.inspectUserKeys(u)
		item := SshKeyUser{
			User: u.Name, UID: u.UID, Home: u.Home, Keys: []SshKeyItem{}, Permission: st.perm,
		}
		if st.errReason != "" {
			msg := st.errText
			item.Error = &msg
			if st.errReason == "symlink_blocked" || st.errReason == "path_escape" || st.errReason == "invalid_home" {
				item.Permission.SymlinkBlocked = true
			}
		} else {
			for _, k := range st.keys {
				item.Keys = append(item.Keys, SshKeyItem{
					Type: k.Type, Fingerprint: k.Fingerprint, Comment: k.Comment, Line: k.Line,
				})
			}
		}
		out.Users = append(out.Users, item)
	}
	return out, nil
}

// SshKeyAdd POST /security/ssh-key/add（FR-05）：粘贴单行公钥添加。
func (s *Service) SshKeyAdd(ctx context.Context, actor *authsvc.Identity, req SshKeyAddRequest) (*SshKeyAddResult, error) {
	userName := strings.TrimSpace(req.User)
	var errs []errcode.FieldError
	if userName == "" || !existingNamePattern.MatchString(userName) {
		errs = append(errs, fieldErr("user", "user 不能为空且仅允许字母/数字/._-", "user is required and may contain only letters, digits, . _ -"))
	}
	if strings.TrimSpace(req.PublicKey) == "" {
		errs = append(errs, fieldErr("publicKey", "publicKey 不能为空", "publicKey is required"))
	}
	if len(errs) > 0 {
		return nil, invalidParam(errs...)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeSSHKey)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	u, ok := findUserByName(users, userName)
	if !ok {
		return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": userName})
	}
	if !manageableUID(u.UID) {
		return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": userName, "reason": "protected"})
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("ssh_key_add",
			"将为用户 "+userName+" 添加 SSH 访问公钥", "An SSH authorized key will be added for user "+userName,
			map[string]any{"user": userName})}
		return nil, confirmError(risks, false, false)
	}
	pk, kerr := parsePublicKeyForAdd(req.PublicKey)
	if kerr != nil {
		return nil, kerr
	}
	st := s.inspectUserKeys(u)
	if st.errReason != "" {
		switch st.errReason {
		case "symlink_blocked", "path_escape", "invalid_home", "not_regular", "file_too_large", "not_directory":
			return nil, sshKeyPathErr(st.errReason)
		default:
			return nil, secFileIO("authorized_keys_unreadable", st.errText)
		}
	}
	for _, k := range st.keys {
		if k.Fingerprint == pk.Fingerprint {
			return nil, errcode.ErrSecSSHKeyDuplicate.WithData(map[string]any{"fingerprint": pk.Fingerprint})
		}
	}
	existing := string(st.content)
	var lineNo int
	var newContent string
	if st.fileExists {
		if existing != "" && !strings.HasSuffix(existing, "\n") {
			existing += "\n"
		}
		lineNo = strings.Count(existing, "\n") + 1
		newContent = existing + pk.Normalized + "\n"
	} else {
		lineNo = 1
		newContent = pk.Normalized + "\n"
	}
	if st.fileExists {
		if _, berr := s.backupFilePath("ssh", st.authFile, st.content); berr != nil {
			return nil, secBackupFailed("ssh")
		}
	}
	if !st.dirExists {
		if merr := s.fs.MkdirAll(st.sshDir, 0o700); merr != nil {
			return nil, secFileIO("mkdir_failed", sanitizeText(merr.Error(), 200))
		}
		if cerr := s.fs.Chown(st.sshDir, u.UID, u.GID); cerr != nil {
			return nil, secFileIO("chown_failed", sanitizeText(cerr.Error(), 200))
		}
	}
	if st.fileExists {
		if werr := s.fs.WriteFileAtomic(st.authFile, []byte(newContent), st.fileMode); werr != nil {
			return nil, secFileIO("write_failed", sanitizeText(werr.Error(), 200))
		}
	} else {
		if werr := s.fs.WriteFileAtomic(st.authFile, []byte(newContent), 0o600); werr != nil {
			return nil, secFileIO("write_failed", sanitizeText(werr.Error(), 200))
		}
		if cerr := s.fs.Chown(st.authFile, u.UID, u.GID); cerr != nil {
			_ = s.fs.Remove(st.authFile)
			return nil, secFileIO("chown_failed", sanitizeText(cerr.Error(), 200))
		}
	}
	after := s.inspectUserKeys(u)
	perm := after.perm
	if after.errReason != "" {
		perm = st.perm
		perm.Compliant = false
	}
	s.recordAudit(ctx, actor, AuditActionSSHKeyAdded, ObjectTypeSSHAuthorizedKey, pk.Fingerprint, map[string]any{
		"user": userName, "type": pk.Type, "fingerprint": pk.Fingerprint, "comment": pk.Comment,
	}, "success")
	return &SshKeyAddResult{
		User: userName, Added: true,
		Key:        SshKeyItem{Type: pk.Type, Fingerprint: pk.Fingerprint, Comment: pk.Comment, Line: lineNo},
		Permission: perm,
	}, nil
}

// SshKeyDelete POST /security/ssh-key/delete（FR-05）：按指纹删除（同指纹多行一并删除）。
func (s *Service) SshKeyDelete(ctx context.Context, actor *authsvc.Identity, req SshKeyDeleteRequest) (*SshKeyDeleteResult, error) {
	userName := strings.TrimSpace(req.User)
	var errs []errcode.FieldError
	if userName == "" || !existingNamePattern.MatchString(userName) {
		errs = append(errs, fieldErr("user", "user 不能为空且仅允许字母/数字/._-", "user is required and may contain only letters, digits, . _ -"))
	}
	fingerprint := strings.TrimSpace(req.Fingerprint)
	if !sshKeyFingerprintPattern.MatchString(fingerprint) {
		errs = append(errs, fieldErr("fingerprint", "指纹格式须为 SHA256:<43 位 base64>", "fingerprint must match SHA256:<43 base64 chars>"))
	}
	if len(errs) > 0 {
		return nil, invalidParam(errs...)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeSSHKey)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	u, ok := findUserByName(users, userName)
	if !ok {
		return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": userName})
	}
	if !manageableUID(u.UID) {
		return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": userName, "reason": "protected"})
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("ssh_key_delete",
			"将从用户 "+userName+" 的 authorized_keys 中删除公钥 "+fingerprint,
			"The public key "+fingerprint+" will be removed from user "+userName+"'s authorized_keys",
			map[string]any{"user": userName, "fingerprint": fingerprint})}
		return nil, confirmError(risks, false, false)
	}
	st := s.inspectUserKeys(u)
	if st.errReason != "" {
		switch st.errReason {
		case "symlink_blocked", "path_escape", "invalid_home", "not_regular", "file_too_large", "not_directory":
			return nil, sshKeyPathErr(st.errReason)
		default:
			return nil, secFileIO("authorized_keys_unreadable", st.errText)
		}
	}
	matched := make([]sshKeyRecord, 0)
	for _, k := range st.keys {
		if k.Fingerprint == fingerprint {
			matched = append(matched, k)
		}
	}
	if len(matched) == 0 {
		return nil, errcode.ErrSecSSHKeyNotFound.WithData(map[string]any{"fingerprint": fingerprint})
	}
	removeLines := make(map[int]bool, len(matched))
	for _, k := range matched {
		removeLines[k.Line] = true
	}
	lines := strings.Split(strings.ReplaceAll(string(st.content), "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for i, line := range lines {
		if removeLines[i+1] {
			continue
		}
		kept = append(kept, line)
	}
	// 去掉结尾由 Split 产生的空行后再统一补换行。
	for len(kept) > 0 && kept[len(kept)-1] == "" {
		kept = kept[:len(kept)-1]
	}
	newContent := ""
	if len(kept) > 0 {
		newContent = strings.Join(kept, "\n") + "\n"
	}
	remaining := len(parseAuthorizedKeysContent(newContent))
	if _, berr := s.backupFilePath("ssh", st.authFile, st.content); berr != nil {
		return nil, secBackupFailed("ssh")
	}
	if werr := s.fs.WriteFileAtomic(st.authFile, []byte(newContent), st.fileMode); werr != nil {
		return nil, secFileIO("write_failed", sanitizeText(werr.Error(), 200))
	}
	s.recordAudit(ctx, actor, AuditActionSSHKeyDeleted, ObjectTypeSSHAuthorizedKey, fingerprint, map[string]any{
		"user": userName, "fingerprint": fingerprint, "comment": matched[0].Comment,
	}, "success")
	return &SshKeyDeleteResult{
		User: userName, Deleted: true, Fingerprint: fingerprint, RemainingCount: remaining,
	}, nil
}

// SshKeyFixPermissions POST /security/ssh-key/fix-permissions（FR-05）。
func (s *Service) SshKeyFixPermissions(ctx context.Context, actor *authsvc.Identity, req SshKeyFixRequest) (*SshKeyFixResult, error) {
	return s.fixKeyPermissions(ctx, actor, strings.TrimSpace(req.User), req.ConfirmDanger, false, false, false)
}

// fixKeyPermissions 是权限修正内部实现（skipConfirm/suppressAudit/lockHeld 供巡检修复复用）。
func (s *Service) fixKeyPermissions(ctx context.Context, actor *authsvc.Identity, userFilter string, confirmDanger, skipConfirm, suppressAudit, lockHeld bool) (*SshKeyFixResult, error) {
	if userFilter != "" && (len(userFilter) > 64 || !existingNamePattern.MatchString(userFilter)) {
		return nil, invalidParam(fieldErr("user", "user 含非法字符", "user contains invalid characters"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if !lockHeld {
		unlock, lerr := s.lockScope(LockScopeSSHKey)
		if lerr != nil {
			return nil, lerr
		}
		defer unlock()
	}
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	var targets []passwdEntry
	if userFilter != "" {
		u, ok := findUserByName(users, userFilter)
		if !ok {
			return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": userFilter})
		}
		if !manageableUID(u.UID) {
			return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": userFilter, "reason": "protected"})
		}
		targets = []passwdEntry{u}
	} else {
		for _, u := range users {
			if manageableUID(u.UID) {
				targets = append(targets, u)
			}
		}
		sort.Slice(targets, func(i, j int) bool {
			if targets[i].UID != targets[j].UID {
				return targets[i].UID < targets[j].UID
			}
			return targets[i].Name < targets[j].Name
		})
	}
	if !skipConfirm && !confirmDanger {
		msgZh := "将修正可管理用户的 .ssh 目录权限（700）、authorized_keys 权限（600）与属主"
		msgEn := "The .ssh directory (700), authorized_keys (600) permissions and ownership will be fixed for manageable users"
		if userFilter != "" {
			msgZh = "将修正用户 " + userFilter + " 的 .ssh 目录权限（700）、authorized_keys 权限（600）与属主"
			msgEn = "The .ssh directory (700), authorized_keys (600) permissions and ownership will be fixed for user " + userFilter
		}
		risks := []map[string]any{riskItem("ssh_key_fix_permissions", msgZh, msgEn)}
		return nil, confirmError(risks, false, false)
	}
	// 组信息读取失败按空处理：仅影响主组归并，不阻断权限修正。
	groups, _ := s.readGroup()
	fixed := make([]SshKeyFixItem, 0)
	skipped := make([]SshKeySkipItem, 0)
	for _, u := range targets {
		changes, skipReason, ferr := s.fixUserKeyPerms(u, groups)
		if ferr != nil {
			return nil, ferr
		}
		if skipReason != "" {
			skipped = append(skipped, SshKeySkipItem{User: u.Name, Reason: skipReason})
			continue
		}
		if len(changes) > 0 {
			fixed = append(fixed, SshKeyFixItem{User: u.Name, Changes: changes})
		}
	}
	changed := len(fixed) > 0
	if changed && !suppressAudit {
		objectID := userFilter
		if objectID == "" {
			objectID = "all"
		}
		detailFixed := make([]map[string]any, 0, len(fixed))
		for _, f := range fixed {
			detailFixed = append(detailFixed, map[string]any{"user": f.User, "changes": f.Changes})
		}
		s.recordAudit(ctx, actor, AuditActionSSHKeyPermissionFixed, ObjectTypeSSHAuthorizedKey, objectID, map[string]any{
			"fixed": detailFixed,
		}, "success")
	}
	return &SshKeyFixResult{Changed: changed, Fixed: fixed, Skipped: skipped}, nil
}

// fixUserKeyPerms 修正单个用户的 .ssh / authorized_keys 权限与属主；符号链接或
// 非常规路径跳过（返回 skipReason=symlink_or_invalid）。
func (s *Service) fixUserKeyPerms(u passwdEntry, groups []groupEntry) (changes []string, skipReason string, err error) {
	home := validateHome(u)
	if home == "" {
		return nil, "symlink_or_invalid", nil
	}
	sshDir := path.Join(home, ".ssh")
	authFile := path.Join(sshDir, "authorized_keys")
	groupName := groupNameByGID(groups, u.GID)
	if groupName == "" {
		groupName = strconv.Itoa(u.GID)
	}
	ownerTag := u.Name + ":" + groupName
	changes = make([]string, 0, 4)
	dirMeta, derr := s.fs.Lstat(sshDir)
	if derr != nil {
		if errIsNotExist(derr) {
			return changes, "", nil // 无 .ssh：无需修正
		}
		return nil, "", secFileIO("ssh_dir_stat_failed", sanitizeText(derr.Error(), 200))
	}
	if dirMeta.IsSymlink || !dirMeta.IsDir {
		return nil, "symlink_or_invalid", nil
	}
	if dirMeta.Mode.Perm() != 0o700 {
		old := modeString(dirMeta.Mode)
		if cerr := s.fs.Chmod(sshDir, 0o700); cerr != nil {
			return nil, "", secFileIO("chmod_failed", sanitizeText(cerr.Error(), 200))
		}
		changes = append(changes, fmt.Sprintf("ssh_dir_mode:%s->700", old))
	}
	if !ownerMatches(dirMeta, u.UID, u.GID) {
		if cerr := s.fs.Chown(sshDir, u.UID, u.GID); cerr != nil {
			return nil, "", secFileIO("chown_failed", sanitizeText(cerr.Error(), 200))
		}
		changes = append(changes, "owner:"+ownerTag)
	}
	fileMeta, ferr := s.fs.Lstat(authFile)
	if ferr != nil {
		if errIsNotExist(ferr) {
			return changes, "", nil
		}
		return nil, "", secFileIO("authorized_keys_stat_failed", sanitizeText(ferr.Error(), 200))
	}
	if fileMeta.IsSymlink || !fileMeta.IsRegular {
		return nil, "symlink_or_invalid", nil
	}
	if fileMeta.Mode.Perm() != 0o600 {
		old := modeString(fileMeta.Mode)
		if cerr := s.fs.Chmod(authFile, 0o600); cerr != nil {
			return nil, "", secFileIO("chmod_failed", sanitizeText(cerr.Error(), 200))
		}
		changes = append(changes, fmt.Sprintf("authorized_keys_mode:%s->600", old))
	}
	if !ownerMatches(fileMeta, u.UID, u.GID) {
		if cerr := s.fs.Chown(authFile, u.UID, u.GID); cerr != nil {
			return nil, "", secFileIO("chown_failed", sanitizeText(cerr.Error(), 200))
		}
		changes = append(changes, "owner:"+ownerTag)
	}
	return changes, "", nil
}
