package serversecurity

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// sudoers.go 承载 sudoers.d 授权项管理（FR-14）：列表全量只读展示（外部文件
// 只读；面板管理文件以首行标记 # dougong: managed sudoers 判定）、面板管理
// 授权项保存/删除（备份→临时文件 0600→visudo -cf→原子替换→visudo -c 全量校验
// →失败恢复并重校验；不编辑 /etc/sudoers 主文件，I-21）。

var sudoGrantLinePattern = regexp.MustCompile(`^(\S+)\s+([^\s=]+)\s*=\s*\(([^)]*)\)\s*(.*)$`)

// sudoFileEntry 是 sudoers.d 单文件解析结论。
type sudoFileEntry struct {
	FileName   string
	Managed    bool
	Mode       *string
	Owner      *string
	Grants     []SudoGrant
	ParseError string
}

// parseSudoersContent 解析 sudoers 文件：首行精确匹配面板管理标记；跳过空行/
// 注释行/Defaults 等非授权行；无法解析的授权行记录 parseError，grants 保留成功项。
func parseSudoersContent(content string) (managed bool, grants []SudoGrant, parseErr string) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) > 0 && strings.TrimRight(lines[0], "\r") == SudoersManagedMarker {
		managed = true
	}
	grants = make([]SudoGrant, 0)
	errs := make([]string, 0)
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "@") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "defaults") ||
			strings.HasPrefix(strings.ToLower(line), "includedir") {
			continue
		}
		m := sudoGrantLinePattern.FindStringSubmatch(line)
		if m == nil {
			errs = append(errs, "无法解析行："+sanitizeText(line, 80))
			continue
		}
		principal := m[1]
		principalType := "user"
		if strings.HasPrefix(principal, "%") {
			principalType = "group"
			principal = strings.TrimPrefix(principal, "%")
		}
		if principal == "" {
			errs = append(errs, "授权主体为空")
			continue
		}
		rest := strings.TrimSpace(m[4])
		nopasswd := false
		upper := strings.ToUpper(rest)
		switch {
		case strings.HasPrefix(upper, "NOPASSWD:"):
			nopasswd = true
			rest = strings.TrimSpace(rest[len("NOPASSWD:"):])
		case strings.HasPrefix(upper, "PASSWD:"):
			rest = strings.TrimSpace(rest[len("PASSWD:"):])
		}
		if rest == "" {
			errs = append(errs, "授权命令为空")
			continue
		}
		grant := SudoGrant{PrincipalType: principalType, Principal: principal, Nopasswd: nopasswd, Commands: []string{}}
		if strings.EqualFold(rest, "ALL") {
			grant.CommandsAll = true
		} else {
			cmds := make([]string, 0)
			bad := false
			for _, part := range strings.Split(rest, ",") {
				c := strings.TrimSpace(part)
				if c == "" {
					bad = true
					break
				}
				cmds = append(cmds, c)
			}
			if bad {
				errs = append(errs, "授权命令列表含空项")
				continue
			}
			grant.Commands = cmds
		}
		grants = append(grants, grant)
	}
	if len(errs) > 0 {
		parseErr = strings.Join(errs, "; ")
		parseErr = sanitizeText(parseErr, 200)
		if len(grants) == 0 {
			grants = nil
		}
	}
	return managed, grants, parseErr
}

// renderSudoersContent 渲染面板管理 sudoers 文件（首行标记 + 单条授权行）。
func renderSudoersContent(principalType, principal string, commandsAll bool, commands []string, nopasswd bool) string {
	principalPart := principal
	if principalType == "group" {
		principalPart = "%" + principal
	}
	cmdPart := "ALL"
	if !commandsAll {
		cmdPart = strings.Join(commands, ", ")
	}
	line := principalPart + " ALL=(ALL) "
	if nopasswd {
		line += "NOPASSWD: "
	}
	line += cmdPart
	return SudoersManagedMarker + "\n" + line + "\n"
}

// sudoFileNameFor 由主体推导面板管理文件名（dougong-user-<name> / dougong-group-<name>）。
func sudoFileNameFor(principalType, principal string) string {
	if principalType == "group" {
		return "dougong-group-" + principal
	}
	return "dougong-user-" + principal
}

// sudoFileItemOf 读取并组装单文件摘要（不存在 exists=false；不可读如实 parseError）。
func (s *Service) sudoFileItemOf(fileName string) (item SudoFileItem, exists bool, err error) {
	logical := path.Join(SudoersDir, fileName)
	meta, lerr := s.fs.Lstat(logical)
	if lerr != nil {
		if errIsNotExist(lerr) {
			return SudoFileItem{FileName: fileName, Grants: []SudoGrant{}}, false, nil
		}
		return SudoFileItem{FileName: fileName}, true, lerr
	}
	item = SudoFileItem{FileName: fileName, Grants: []SudoGrant{}}
	if meta.IsSymlink || !meta.IsRegular {
		msg := "not_regular"
		item.ParseError = &msg
		item.Grants = nil
		return item, true, nil
	}
	mode := fmt.Sprintf("%04o", meta.Mode.Perm())
	item.Mode = &mode
	item.Owner = s.ownerStringOf(meta)
	if meta.Size > SudoersMaxFileBytes {
		msg := "file_too_large"
		item.ParseError = &msg
		item.Grants = nil
		return item, true, nil
	}
	content, rerr := s.fs.ReadFile(logical)
	if rerr != nil {
		msg := "file_unreadable"
		item.ParseError = &msg
		item.Grants = nil
		return item, true, nil
	}
	managed, grants, parseErr := parseSudoersContent(string(content))
	item.Managed = managed
	item.Grants = grants
	if parseErr != "" {
		pe := parseErr
		item.ParseError = &pe
	}
	return item, true, nil
}

// ownerStringOf 解析文件属主为 "user:group"（无属主信息返回 nil）。
func (s *Service) ownerStringOf(meta FileMeta) *string {
	if !meta.HasOwner {
		return nil
	}
	userName := fmt.Sprintf("%d", meta.OwnerUID)
	if users, err := s.readPasswd(); err == nil {
		for _, u := range users {
			if u.UID == meta.OwnerUID {
				userName = u.Name
				break
			}
		}
	}
	groupName := fmt.Sprintf("%d", meta.OwnerGID)
	if groups, err := s.readGroup(); err == nil {
		for _, g := range groups {
			if g.GID == meta.OwnerGID {
				groupName = g.Name
				break
			}
		}
	}
	v := userName + ":" + groupName
	return &v
}

// SudoList GET /security/sudo/list（FR-14）：sudoers.d 全量只读展示。
func (s *Service) SudoList(ctx context.Context) (*SudoListData, error) {
	_ = ctx
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	out := &SudoListData{Items: []SudoFileItem{}, GeneratedAt: s.now()}
	meta, lerr := s.fs.Lstat(SudoersDir)
	if lerr != nil {
		if errIsNotExist(lerr) {
			out.DirAvailable = false
			return out, nil
		}
		return nil, secFileIO("sudoers_dir_unreadable", sanitizeText(lerr.Error(), 200))
	}
	if meta.IsSymlink || !meta.IsDir {
		return nil, secFileIO("sudoers_dir_unavailable", "")
	}
	entries, derr := s.fs.ReadDir(SudoersDir)
	if derr != nil {
		return nil, secFileIO("sudoers_dir_unreadable", sanitizeText(derr.Error(), 200))
	}
	out.DirAvailable = true
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsRegular && !e.IsSymlink {
			names = append(names, e.Name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		item, _, rerr := s.sudoFileItemOf(name)
		if rerr != nil {
			msg := "file_unreadable"
			item = SudoFileItem{FileName: name, ParseError: &msg, Grants: nil}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

// parseSudoCommands 严格解析 commands（"ALL" 或 1~16 条绝对路径命令数组）。
func parseSudoCommands(raw json.RawMessage) (commandsAll bool, commands []string, fe *errcode.FieldError) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		e := fieldErr("commands", "commands 不能为空（须为 \"ALL\" 或命令数组）", "commands is required (\"ALL\" or a command array)")
		return false, nil, &e
	}
	if strings.HasPrefix(trimmed, "\"") {
		var s string
		if err := json.Unmarshal([]byte(trimmed), &s); err != nil || s != "ALL" {
			e := fieldErr("commands", "commands 字符串只允许 \"ALL\"", "commands string must be \"ALL\"")
			return false, nil, &e
		}
		return true, []string{}, nil
	}
	if strings.HasPrefix(trimmed, "[") {
		var list []string
		if err := json.Unmarshal([]byte(trimmed), &list); err != nil {
			e := fieldErr("commands", "commands 须为 \"ALL\" 或字符串数组", "commands must be \"ALL\" or an array of strings")
			return false, nil, &e
		}
		if len(list) < 1 || len(list) > SudoersMaxCommands {
			e := fieldErr("commands", fmt.Sprintf("命令数组长度须为 1~%d", SudoersMaxCommands), fmt.Sprintf("command array length must be 1-%d", SudoersMaxCommands))
			return false, nil, &e
		}
		for _, c := range list {
			if !sudoCommandPattern.MatchString(c) {
				e := fieldErr("commands", "命令须为绝对路径且仅允许字母数字与 _ . / + @ : = -", "each command must be an absolute path with letters, digits and _ . / + @ : = - only")
				return false, nil, &e
			}
		}
		return false, list, nil
	}
	e := fieldErr("commands", "commands 须为 \"ALL\" 或命令数组", "commands must be \"ALL\" or an array of commands")
	return false, nil, &e
}

// SudoSave POST /security/sudo/save（FR-14）：新建/更新面板管理授权项。
func (s *Service) SudoSave(ctx context.Context, actor *authsvc.Identity, req SudoSaveRequest) (*SudoSaveResult, error) {
	principalType := strings.TrimSpace(req.PrincipalType)
	principal := strings.TrimSpace(req.Principal)
	var errs []errcode.FieldError
	if principalType != "user" && principalType != "group" {
		errs = append(errs, fieldErr("principalType", "principalType 须为 user 或 group", "principalType must be user or group"))
	}
	if !sudoPrincipalPattern.MatchString(principal) {
		errs = append(errs, fieldErr("principal", "principal 须以小写字母开头，仅含小写字母/数字/_/-，最长 32 字符",
			"principal must start with a lowercase letter and contain only lowercase letters, digits, _ or - (max 32 chars)"))
	}
	commandsAll, commands, cmdErr := parseSudoCommands(req.Commands)
	if cmdErr != nil {
		errs = append(errs, *cmdErr)
	}
	if len(errs) > 0 {
		if cmdErr != nil {
			return nil, invalidParamReason("invalid_commands", errs...)
		}
		return nil, invalidParam(errs...)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeSudoers)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	// 授权主体存在性校验（用户查 /etc/passwd，组查 /etc/group）。
	if principalType == "user" {
		users, uerr := s.readPasswd()
		if uerr != nil {
			return nil, secFileIO("passwd_unreadable", sanitizeText(uerr.Error(), 200))
		}
		if _, ok := findUserByName(users, principal); !ok {
			return nil, errcode.ErrSecSudoPrincipalInvalid.WithData(map[string]any{"field": "principal", "principalType": principalType})
		}
	} else {
		groups, gerr := s.readGroup()
		if gerr != nil {
			return nil, secFileIO("group_unreadable", sanitizeText(gerr.Error(), 200))
		}
		if _, ok := findGroupByName(groups, principal); !ok {
			return nil, errcode.ErrSecSudoPrincipalInvalid.WithData(map[string]any{"field": "principal", "principalType": principalType})
		}
	}
	fileName := sudoFileNameFor(principalType, principal)
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("sudo_grant_save",
			"将保存 sudo 授权文件 "+fileName, "The sudo grant file will be saved: "+fileName,
			map[string]any{"fileName": fileName})}
		return nil, confirmError(risks, false, false)
	}
	dirMeta, derr := s.fs.Lstat(SudoersDir)
	if derr != nil {
		if errIsNotExist(derr) {
			return nil, errcode.ErrSecSudoFileNotManaged.WithData(map[string]any{"fileName": fileName, "reason": "dir_unavailable"})
		}
		return nil, secFileIO("sudoers_dir_unreadable", sanitizeText(derr.Error(), 200))
	}
	if dirMeta.IsSymlink || !dirMeta.IsDir || !s.fs.WritableDir(SudoersDir) {
		return nil, errcode.ErrSecSudoFileNotManaged.WithData(map[string]any{"fileName": fileName, "reason": "dir_unavailable"})
	}
	targetPath := path.Join(SudoersDir, fileName)
	var existing []byte
	existed := false
	origMode := fs.FileMode(0o600)
	if meta, lerr := s.fs.Lstat(targetPath); lerr == nil {
		if meta.IsSymlink || !meta.IsRegular {
			return nil, errcode.ErrSecSudoFileNotManaged.WithData(map[string]any{"fileName": fileName, "reason": "not_managed"})
		}
		existed = true
		origMode = meta.Mode.Perm()
		if origMode == 0 {
			origMode = 0o600
		}
		content, rerr := s.fs.ReadFile(targetPath)
		if rerr != nil {
			return nil, secFileIO("sudo_file_unreadable", sanitizeText(rerr.Error(), 200))
		}
		existing = content
		firstLine := strings.TrimRight(strings.SplitN(strings.ReplaceAll(string(existing), "\r\n", "\n"), "\n", 2)[0], "\r")
		if firstLine != SudoersManagedMarker {
			return nil, errcode.ErrSecSudoFileNotManaged.WithData(map[string]any{"fileName": fileName})
		}
	} else if !errIsNotExist(lerr) {
		return nil, secFileIO("sudo_file_stat_failed", sanitizeText(lerr.Error(), 200))
	}
	newContent := renderSudoersContent(principalType, principal, commandsAll, commands, req.Nopasswd)
	if existed && string(existing) == newContent {
		item, _, ierr := s.sudoFileItemOf(fileName)
		if ierr != nil {
			return nil, secFileIO("sudo_file_unreadable", sanitizeText(ierr.Error(), 200))
		}
		return &SudoSaveResult{FileName: fileName, Created: false, Changed: false, File: item}, nil
	}
	created := !existed
	backupFile := ""
	if existed {
		bp, berr := s.backupFilePath("sudoers", targetPath, existing)
		if berr != nil {
			return nil, secBackupFailed("sudoers")
		}
		backupFile = bp
	}
	// 临时文件同目录 0600 → visudo -cf 校验 → 原子替换 → visudo -c 全量校验。
	tmpPath := path.Join(SudoersDir, fileName+".dougong.tmp")
	if werr := s.fs.WriteFileAtomic(tmpPath, []byte(newContent), 0o600); werr != nil {
		return nil, secFileIO("write_failed", sanitizeText(werr.Error(), 200))
	}
	if vout, verr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "visudo", "-cf", tmpPath); verr != nil {
		_ = s.fs.Remove(tmpPath)
		return nil, secValidationRolledBack("sudoers", firstLineOf(vout, verr.Error(), 200))
	}
	if rerr := s.fs.Rename(tmpPath, targetPath); rerr != nil {
		_ = s.fs.Remove(tmpPath)
		return nil, secFileIO("write_failed", sanitizeText(rerr.Error(), 200))
	}
	if vout, verr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "visudo", "-c"); verr != nil {
		detail := firstLineOf(vout, verr.Error(), 200)
		restoreErr := s.restoreFile(targetPath, existing, existed, origMode)
		if restoreErr != nil {
			return nil, secRollbackFailed("sudoers", sanitizeText(restoreErr.Error(), 200))
		}
		// 恢复备份后复验原文件，尽力而为（不改写已回滚结论）。
		_, _ = s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "visudo", "-c")
		return nil, secValidationRolledBack("sudoers", detail)
	}
	item, _, ierr := s.sudoFileItemOf(fileName)
	if ierr != nil {
		return nil, secFileIO("sudo_file_unreadable", sanitizeText(ierr.Error(), 200))
	}
	var backupPtr *string
	if backupFile != "" {
		bf := backupFile
		backupPtr = &bf
	}
	auditAction := AuditActionSudoGrantUpdated
	if created {
		auditAction = AuditActionSudoGrantCreated
	}
	s.recordAudit(ctx, actor, auditAction, ObjectTypeSudoGrant, fileName, map[string]any{
		"fileName": fileName, "principalType": principalType, "principal": principal,
		"commandsAll": commandsAll, "commands": commands, "nopasswd": req.Nopasswd, "backupFile": backupPtr,
	}, "success")
	return &SudoSaveResult{FileName: fileName, Created: created, Changed: true, File: item}, nil
}

// SudoDelete POST /security/sudo/delete（FR-14）：仅面板管理文件；备份 + visudo -c 校验失败恢复。
func (s *Service) SudoDelete(ctx context.Context, actor *authsvc.Identity, req SudoDeleteRequest) (*SudoDeleteResult, error) {
	fileName := strings.TrimSpace(req.FileName)
	if !sudoFileNamePattern.MatchString(fileName) {
		return nil, invalidParam(fieldErr("fileName", "fileName 须以小写字母开头，仅含小写字母/数字/_/-，最长 32 字符（不得含 / 或 ..）",
			"fileName must start with a lowercase letter and contain only lowercase letters, digits, _ or - (no / or ..)"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeSudoers)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	targetPath := path.Join(SudoersDir, fileName)
	meta, lerr2 := s.fs.Lstat(targetPath)
	if lerr2 != nil {
		if errIsNotExist(lerr2) {
			return nil, errcode.ErrSecSudoFileNotFound.WithData(map[string]any{"fileName": fileName})
		}
		return nil, secFileIO("sudo_file_stat_failed", sanitizeText(lerr2.Error(), 200))
	}
	if meta.IsSymlink || !meta.IsRegular {
		return nil, errcode.ErrSecSudoFileNotManaged.WithData(map[string]any{"fileName": fileName, "reason": "not_managed"})
	}
	content, rerr := s.fs.ReadFile(targetPath)
	if rerr != nil {
		return nil, secFileIO("sudo_file_unreadable", sanitizeText(rerr.Error(), 200))
	}
	firstLine := strings.TrimRight(strings.SplitN(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n", 2)[0], "\r")
	if firstLine != SudoersManagedMarker {
		return nil, errcode.ErrSecSudoFileNotManaged.WithData(map[string]any{"fileName": fileName})
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("sudo_grant_delete",
			"将删除 sudo 授权文件 "+fileName, "The sudo grant file will be deleted: "+fileName,
			map[string]any{"fileName": fileName})}
		return nil, confirmError(risks, false, false)
	}
	bp, berr := s.backupFilePath("sudoers", targetPath, content)
	if berr != nil {
		return nil, secBackupFailed("sudoers")
	}
	origMode := meta.Mode.Perm()
	if origMode == 0 {
		origMode = 0o600
	}
	if rerr := s.fs.Remove(targetPath); rerr != nil {
		return nil, secFileIO("remove_failed", sanitizeText(rerr.Error(), 200))
	}
	if vout, verr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "visudo", "-c"); verr != nil {
		detail := firstLineOf(vout, verr.Error(), 200)
		restoreErr := s.fs.WriteFileAtomic(targetPath, content, origMode)
		if restoreErr != nil {
			return nil, secRollbackFailed("sudoers", sanitizeText(restoreErr.Error(), 200))
		}
		// 恢复备份后复验原文件，尽力而为（不改写已回滚结论）。
		_, _ = s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "visudo", "-c")
		return nil, secValidationRolledBack("sudoers", detail)
	}
	s.recordAudit(ctx, actor, AuditActionSudoGrantDeleted, ObjectTypeSudoGrant, fileName, map[string]any{
		"fileName": fileName, "backupFile": bp,
	}, "success")
	return &SudoDeleteResult{FileName: fileName, Deleted: true}, nil
}

// sudoSourcesForUser 汇总用户详情中的 sudo 授权来源（只读；解析失败文件不出现）。
func (s *Service) sudoSourcesForUser(u passwdEntry, memberships []UserGroupMembership) []SudoSource {
	out := make([]SudoSource, 0)
	entries, err := s.fs.ReadDir(SudoersDir)
	if err != nil {
		return out
	}
	groupSet := make(map[string]bool, len(memberships))
	for _, m := range memberships {
		groupSet[m.Name] = true
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsRegular && !e.IsSymlink {
			names = append(names, e.Name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		logical := path.Join(SudoersDir, name)
		meta, lerr := s.fs.Stat(logical)
		if lerr != nil || meta.Size > SudoersMaxFileBytes {
			continue
		}
		content, rerr := s.fs.ReadFile(logical)
		if rerr != nil {
			continue
		}
		// 解析失败按无授权项降级（仅影响 sudo 来源摘要展示，不阻断列表）。
		managed, grants, _ := parseSudoersContent(string(content))
		for _, g := range grants {
			match := false
			if g.PrincipalType == "user" && g.Principal == u.Name {
				match = true
			}
			if g.PrincipalType == "group" && groupSet[g.Principal] {
				match = true
			}
			if !match {
				continue
			}
			cmds := g.Commands
			if cmds == nil {
				cmds = []string{}
			}
			out = append(out, SudoSource{
				FileName: name, Managed: managed, Nopasswd: g.Nopasswd,
				CommandsAll: g.CommandsAll, Commands: cmds,
			})
		}
	}
	return out
}
