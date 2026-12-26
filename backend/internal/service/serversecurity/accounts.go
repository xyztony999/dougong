package serversecurity

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// accounts.go 承载 Linux 系统用户与用户组实况读取（/etc/passwd、/etc/group、
// /etc/shadow、/etc/shells）与写操作（FR-10~FR-13）：root 与系统账号保护、
// 用户名/shell/组校验、write 命令参数数组（R-08）、密码仅经 stdin 注入且
// 不落日志/审计/库（I-20）。

// 系统账号文件逻辑路径（白名单）。
const (
	passwdFile = "/etc/passwd"
	groupFile  = "/etc/group"
	shadowFile = "/etc/shadow"
	shellsFile = "/etc/shells"
)

var (
	// accountNamePattern 是用户名/组名规则（^[a-z_][a-z0-9_-]{0,31}$）。
	accountNamePattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	// existingNamePattern 是既有用户名（查重/命令前置）的宽松安全字符集。
	existingNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
	// sudoPrincipalPattern 是 sudo 授权主体文件名规则（^[a-z][a-z0-9_-]{0,31}$）。
	sudoPrincipalPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
	// sudoCommandPattern 是 sudo 授权命令白名单（绝对路径，无空白/逗号/#/换行）。
	sudoCommandPattern = regexp.MustCompile(`^/[A-Za-z0-9_./+@:=-]+$`)
	// sudoFileNamePattern 是 sudoers.d 文件名规则（^[a-z][a-z0-9_-]{0,31}$）。
	sudoFileNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
)

// passwdEntry 是 /etc/passwd 单行。
type passwdEntry struct {
	Name    string
	UID     int
	GID     int
	Comment string
	Home    string
	Shell   string
}

// groupEntry 是 /etc/group 单行。
type groupEntry struct {
	Name    string
	GID     int
	Members []string
}

// shadowEntry 是 /etc/shadow 单行（仅口令字段；哈希绝不外泄）。
type shadowEntry struct {
	Password string
}

// isRegularUID 普通登录用户 UID 区间：1000 <= uid < 65534。
func isRegularUID(uid int) bool {
	return uid >= RegularUIDMin && uid < RegularUIDMaxExclusive
}

// manageableUID 公钥可管理用户：root（UID 0）+ 普通登录用户。
func manageableUID(uid int) bool {
	return uid == 0 || isRegularUID(uid)
}

// readSystemFile 读取系统文件（不存在/不可读返回错误）。
func (s *Service) readSystemFile(logicalPath string) (string, error) {
	data, err := s.fs.ReadFile(logicalPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// readPasswd 解析 /etc/passwd（格式异常行跳过）。
func (s *Service) readPasswd() ([]passwdEntry, error) {
	content, err := s.readSystemFile(passwdFile)
	if err != nil {
		return nil, fmt.Errorf("read passwd: %w", err)
	}
	out := make([]passwdEntry, 0)
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) < 7 || fields[0] == "" {
			continue
		}
		uid, uerr := strconv.Atoi(fields[2])
		gid, gerr := strconv.Atoi(fields[3])
		if uerr != nil || gerr != nil {
			continue
		}
		out = append(out, passwdEntry{
			Name: fields[0], UID: uid, GID: gid, Comment: fields[4], Home: fields[5], Shell: fields[6],
		})
	}
	return out, nil
}

// readGroup 解析 /etc/group。
func (s *Service) readGroup() ([]groupEntry, error) {
	content, err := s.readSystemFile(groupFile)
	if err != nil {
		return nil, fmt.Errorf("read group: %w", err)
	}
	out := make([]groupEntry, 0)
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) < 4 || fields[0] == "" {
			continue
		}
		gid, gerr := strconv.Atoi(fields[2])
		if gerr != nil {
			continue
		}
		members := make([]string, 0)
		if fields[3] != "" {
			for _, m := range strings.Split(fields[3], ",") {
				if t := strings.TrimSpace(m); t != "" {
					members = append(members, t)
				}
			}
		}
		out = append(out, groupEntry{Name: fields[0], GID: gid, Members: members})
	}
	return out, nil
}

// readShadow 解析 /etc/shadow（不可读返回 available=false，不报错——列表字段 null）。
func (s *Service) readShadow() (map[string]shadowEntry, bool) {
	content, err := s.readSystemFile(shadowFile)
	if err != nil {
		return nil, false
	}
	out := make(map[string]shadowEntry)
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) < 2 || fields[0] == "" {
			continue
		}
		out[fields[0]] = shadowEntry{Password: fields[1]}
	}
	return out, true
}

// readShells 读取 /etc/shells（登录 shell 白名单）。
func (s *Service) readShells() ([]string, error) {
	content, err := s.readSystemFile(shellsFile)
	if err != nil {
		return nil, fmt.Errorf("read shells: %w", err)
	}
	out := make([]string, 0)
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out, nil
}

// findUserByName 按用户名查找。
func findUserByName(users []passwdEntry, name string) (passwdEntry, bool) {
	for _, u := range users {
		if u.Name == name {
			return u, true
		}
	}
	return passwdEntry{}, false
}

// findUserByRef 全数字按 UID 解析，否则按用户名。
func findUserByRef(users []passwdEntry, ref string) (passwdEntry, bool) {
	if ref == "" {
		return passwdEntry{}, false
	}
	if isAllDigits(ref) {
		uid, err := strconv.Atoi(ref)
		if err == nil {
			for _, u := range users {
				if u.UID == uid {
					return u, true
				}
			}
			return passwdEntry{}, false
		}
	}
	return findUserByName(users, ref)
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// findGroupByName 按组名查找。
func findGroupByName(groups []groupEntry, name string) (groupEntry, bool) {
	for _, g := range groups {
		if g.Name == name {
			return g, true
		}
	}
	return groupEntry{}, false
}

// findGroupByGID 按 GID 查找。
func findGroupByGID(groups []groupEntry, gid int) (groupEntry, bool) {
	for _, g := range groups {
		if g.GID == gid {
			return g, true
		}
	}
	return groupEntry{}, false
}

// shadowFlags 计算口令派生布尔（shadow 不可读 → 全部 nil）。
func shadowFlags(shadow map[string]shadowEntry, available bool, username string) (locked, passwordSet, emptyPassword *bool) {
	if !available {
		return nil, nil, nil
	}
	entry, ok := shadow[username]
	pw := ""
	if ok {
		pw = entry.Password
	}
	l := strings.HasPrefix(pw, "!") || strings.HasPrefix(pw, "*")
	p := strings.Contains(pw, "$")
	e := pw == ""
	return &l, &p, &e
}

// userItemOf 组装列表条目。
func userItemOf(u passwdEntry, shadow map[string]shadowEntry, shadowOK bool) SecurityUserItem {
	regular := isRegularUID(u.UID)
	locked, passwordSet, empty := shadowFlags(shadow, shadowOK, u.Name)
	return SecurityUserItem{
		Username: u.Name, UID: u.UID, GID: u.GID, Comment: u.Comment, Home: u.Home, Shell: u.Shell,
		IsRegular: regular, IsProtected: !regular,
		Locked: locked, PasswordSet: passwordSet, EmptyPassword: empty,
	}
}

// userInvalidErr SEC_023（data.user）。
func userInvalidErr(notFound bool, username string) *errcode.Error {
	if notFound {
		return errcode.ErrSecUserNotFound.WithData(map[string]any{"user": username})
	}
	return errcode.ErrSecUserProtected.WithData(map[string]any{"user": username, "reason": "protected"})
}

// ---------- GET /security/user/list ----------

// UserList GET /security/user/list（FR-10）：搜索/筛选/分页；口令状态仅派生布尔。
func (s *Service) UserList(ctx context.Context, keyword, filter, pageRaw, pageSizeRaw string) (*SecurityUserListData, error) {
	_ = ctx
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(keyword) > 64 {
		return nil, invalidParam(fieldErr("keyword", "关键字不能超过 64 个字符", "keyword must be at most 64 characters"))
	}
	filterV := strings.TrimSpace(filter)
	if filterV == "" {
		filterV = "all"
	}
	switch filterV {
	case "all", "regular", "system", "locked":
	default:
		return nil, invalidParam(fieldErr("filter", "筛选值须为 all / regular / system / locked 之一", "filter must be one of all / regular / system / locked"))
	}
	page, pageSize, perr := parsePage(pageRaw, pageSizeRaw)
	if perr != nil {
		return nil, perr
	}
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	shadow, shadowOK := s.readShadow()
	sort.Slice(users, func(i, j int) bool {
		if users[i].UID != users[j].UID {
			return users[i].UID < users[j].UID
		}
		return users[i].Name < users[j].Name
	})
	kw := strings.ToLower(strings.TrimSpace(keyword))
	matched := make([]SecurityUserItem, 0, len(users))
	for _, u := range users {
		item := userItemOf(u, shadow, shadowOK)
		switch filterV {
		case "regular":
			if !item.IsRegular {
				continue
			}
		case "system":
			if item.IsRegular {
				continue
			}
		case "locked":
			if item.Locked == nil || !*item.Locked {
				continue
			}
		}
		if kw != "" {
			hay := strings.ToLower(u.Name + " " + strconv.Itoa(u.UID) + " " + u.Comment)
			if !strings.Contains(hay, kw) {
				continue
			}
		}
		matched = append(matched, item)
	}
	total := len(matched)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	items := matched[start:end]
	if items == nil {
		items = []SecurityUserItem{}
	}
	return &SecurityUserListData{
		Items: items, Total: total, Page: page, PageSize: pageSize,
		ShadowAvailable: shadowOK, GeneratedAt: s.now(),
	}, nil
}

// parsePage 解析 page/pageSize 查询参数（默认 1/20，上限 100；越界 SEC_001）。
func parsePage(pageRaw, pageSizeRaw string) (int, int, *errcode.Error) {
	page := 1
	pageSize := ListPageSizeDefault
	var errs []errcode.FieldError
	if strings.TrimSpace(pageRaw) != "" {
		v, err := strconv.Atoi(strings.TrimSpace(pageRaw))
		if err != nil || v < 1 {
			errs = append(errs, fieldErr("page", "page 须为大于等于 1 的整数", "page must be an integer >= 1"))
		} else {
			page = v
		}
	}
	if strings.TrimSpace(pageSizeRaw) != "" {
		v, err := strconv.Atoi(strings.TrimSpace(pageSizeRaw))
		if err != nil || v < 1 || v > ListPageSizeMax {
			errs = append(errs, fieldErr("pageSize", "pageSize 须为 1~100 的整数", "pageSize must be an integer between 1 and 100"))
		} else {
			pageSize = v
		}
	}
	if len(errs) > 0 {
		return 0, 0, invalidParam(errs...)
	}
	return page, pageSize, nil
}

// ---------- GET /security/user/detail ----------

// UserDetail GET /security/user/detail（FR-10）：列表字段 + 组/sudo 来源/公钥摘要/会话/最后登录。
func (s *Service) UserDetail(ctx context.Context, userRef string) (*SecurityUserDetail, error) {
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	ref := strings.TrimSpace(userRef)
	if ref == "" {
		return nil, invalidParam(fieldErr("user", "user 不能为空", "user is required"))
	}
	if len(ref) > 64 || strings.ContainsAny(ref, ":\r\n\t ") {
		return nil, invalidParam(fieldErr("user", "user 含非法字符", "user contains invalid characters"))
	}
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	u, ok := findUserByRef(users, ref)
	if !ok {
		return nil, userInvalidErr(true, ref)
	}
	detail, derr := s.buildUserDetail(ctx, u)
	if derr != nil {
		return nil, derr
	}
	return detail, nil
}

// buildUserDetail 组装用户详情（列表字段 + 附加信息；读失败项按约定降级/空）。
func (s *Service) buildUserDetail(ctx context.Context, u passwdEntry) (*SecurityUserDetail, error) {
	// 组信息读取失败按空处理：仅影响主组/附加组归属展示，不阻断详情。
	groups, _ := s.readGroup()
	shadow, shadowOK := s.readShadow()
	item := userItemOf(u, shadow, shadowOK)
	detail := &SecurityUserDetail{
		Username: u.Name, UID: u.UID, GID: u.GID, Comment: u.Comment, Home: u.Home, Shell: u.Shell,
		IsRegular: item.IsRegular, IsProtected: item.IsProtected,
		Locked: item.Locked, PasswordSet: item.PasswordSet, EmptyPassword: item.EmptyPassword,
		Groups:      buildUserGroups(groups, u),
		SudoSources: []SudoSource{},
		SSHKeys:     nil,
		LastLogin:   nil,
		GeneratedAt: s.now(),
	}
	// sudo 来源（只读解析；失败不阻断）。
	detail.SudoSources = s.sudoSourcesForUser(u, detail.Groups)
	// SSH 公钥摘要（仅可管理用户；失败/非可管理用户 → null）。
	if manageableUID(u.UID) {
		state := s.inspectUserKeys(u)
		if state.errReason == "" {
			keys := make([]SSHKeySummaryItem, 0, len(state.keys))
			for _, k := range state.keys {
				keys = append(keys, SSHKeySummaryItem{Type: k.Type, Fingerprint: k.Fingerprint, Comment: k.Comment, Line: k.Line})
			}
			detail.SSHKeys = &SSHKeySummary{Count: len(keys), Keys: keys}
		}
	}
	// 会话（who 尽力而为；命令失败 → null；无会话 → []）。
	detail.Sessions = s.userSessions(ctx, u.Name)
	// 最后登录（lastlog 尽力而为）。
	detail.LastLogin = s.userLastLogin(ctx, u.Name)
	return detail, nil
}

// buildUserGroups 组装用户组归属（主组在前，其余按 GID 升序）。
func buildUserGroups(groups []groupEntry, u passwdEntry) []UserGroupMembership {
	out := make([]UserGroupMembership, 0)
	primaryName := ""
	if pg, ok := findGroupByGID(groups, u.GID); ok {
		primaryName = pg.Name
	} else {
		primaryName = strconv.Itoa(u.GID)
	}
	out = append(out, UserGroupMembership{Name: primaryName, GID: u.GID, Primary: true})
	extra := make([]UserGroupMembership, 0)
	seen := map[int]bool{u.GID: true}
	for _, g := range groups {
		if seen[g.GID] {
			continue
		}
		if containsString(g.Members, u.Name) {
			seen[g.GID] = true
			extra = append(extra, UserGroupMembership{Name: g.Name, GID: g.GID, Primary: false})
		}
	}
	sort.Slice(extra, func(i, j int) bool {
		if extra[i].GID != extra[j].GID {
			return extra[i].GID < extra[j].GID
		}
		return extra[i].Name < extra[j].Name
	})
	out = append(out, extra...)
	return out
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

// userSessions 解析 who 输出（命令失败返回 nil；无会话返回非 nil 空切片）。
func (s *Service) userSessions(ctx context.Context, username string) []UserSession {
	out, err := s.runCmd(ctx, 0, nil, "who")
	if err != nil {
		return nil
	}
	sessions := make([]UserSession, 0)
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != username {
			continue
		}
		sess := UserSession{From: ""}
		if len(fields) > 1 {
			tty := fields[1]
			sess.Tty = &tty
		}
		// 登录时间：date + time 两段（YYYY-MM-DD HH:MM[:SS]）。
		loginAt := ""
		if len(fields) >= 4 {
			datePart, timePart := fields[2], fields[3]
			candidate := datePart + " " + timePart
			for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
				if t, perr := time.Parse(layout, candidate); perr == nil {
					loginAt = t.UTC().Format(time.RFC3339)
					break
				}
			}
		}
		if loginAt != "" {
			sess.LoginAt = &loginAt
		}
		// 来源：最后一对括号内文本。
		if idx := strings.LastIndex(line, "("); idx >= 0 {
			if end := strings.LastIndex(line, ")"); end > idx {
				sess.From = strings.TrimSpace(line[idx+1 : end])
			}
		}
		sessions = append(sessions, sess)
	}
	return sessions
}

// userLastLogin 解析 lastlog -u <username>（尽力而为，失败/未登录返回 nil）。
func (s *Service) userLastLogin(ctx context.Context, username string) *string {
	if !existingNamePattern.MatchString(username) {
		return nil
	}
	out, err := s.runCmd(ctx, 0, nil, "lastlog", "-u", username)
	if err != nil {
		return nil
	}
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "Username") || strings.Contains(line, "Never logged in") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		// 尝试从尾部组合日期时间（lastlog 格式随发行版变化）。
		for i := 2; i < len(fields); i++ {
			rest := strings.Join(fields[i:], " ")
			for _, layout := range []string{
				"Mon Jan _2 15:04:05 -0700 2006",
				"Mon Jan 2 15:04:05 -0700 2006",
				"Mon Jan _2 15:04:05 2006",
				"Mon Jan 2 15:04:05 2006",
				"2006-01-02 15:04:05 -0700",
				"2006-01-02 15:04:05",
			} {
				if t, perr := time.Parse(layout, rest); perr == nil {
					v := t.UTC().Format(time.RFC3339)
					return &v
				}
			}
		}
	}
	return nil
}

// ---------- POST /security/user/create ----------

// UserCreate POST /security/user/create（FR-11）。
func (s *Service) UserCreate(ctx context.Context, actor *authsvc.Identity, req UserCreateRequest) (*UserCreateResult, error) {
	username := req.Username
	var fieldErrs []errcode.FieldError
	if !accountNamePattern.MatchString(username) {
		fieldErrs = append(fieldErrs, fieldErr("username", "用户名须以小写字母或下划线开头，仅含小写字母/数字/_/-，最长 32 字符",
			"username must start with a lowercase letter or underscore and contain only lowercase letters, digits, _ or - (max 32 chars)"))
	}
	shell := strings.TrimSpace(req.Shell)
	if shell == "" {
		fieldErrs = append(fieldErrs, fieldErr("shell", "shell 不能为空", "shell is required"))
	}
	groups := normalizeGroups(req.Groups)
	if len(groups) > 16 {
		fieldErrs = append(fieldErrs, fieldErr("groups", "附加组最多 16 个", "at most 16 supplementary groups"))
	}
	for _, g := range groups {
		if !accountNamePattern.MatchString(g) {
			fieldErrs = append(fieldErrs, fieldErr("groups", "附加组名非法："+g, "invalid supplementary group name: "+g))
			break
		}
	}
	primaryGroup := ""
	if req.PrimaryGroup != nil {
		primaryGroup = strings.TrimSpace(*req.PrimaryGroup)
		if primaryGroup == "" {
			fieldErrs = append(fieldErrs, fieldErr("primaryGroup", "primaryGroup 不能为空字符串", "primaryGroup must not be an empty string"))
		} else if !accountNamePattern.MatchString(primaryGroup) {
			fieldErrs = append(fieldErrs, fieldErr("primaryGroup", "主组名非法", "invalid primary group name"))
		}
	}
	if len(fieldErrs) > 0 {
		return nil, invalidParam(fieldErrs...)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeAccount)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()

	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	allGroups, gerr := s.readGroup()
	if gerr != nil {
		return nil, secFileIO("group_unreadable", sanitizeText(gerr.Error(), 200))
	}
	if _, exists := findUserByName(users, username); exists {
		return nil, errcode.ErrSecUserExists.WithData(map[string]any{"username": username})
	}
	if _, exists := findGroupByName(allGroups, username); exists {
		return nil, errcode.ErrSecUserExists.WithData(map[string]any{"username": username})
	}
	shells, serr := s.readShells()
	if serr != nil {
		return nil, secFileIO("shells_unreadable", sanitizeText(serr.Error(), 200))
	}
	if !containsString(shells, shell) {
		return nil, errcode.ErrSecShellInvalid.WithData(map[string]any{"field": "shell"})
	}
	if primaryGroup != "" {
		g, ok := findGroupByName(allGroups, primaryGroup)
		if !ok {
			return nil, errcode.ErrSecGroupNotFound.WithData(map[string]any{"group": primaryGroup})
		}
		if g.GID < RegularGIDMin {
			return nil, errcode.ErrSecGroupProtected.WithData(map[string]any{"group": primaryGroup})
		}
	}
	for _, gname := range groups {
		g, ok := findGroupByName(allGroups, gname)
		if !ok {
			return nil, errcode.ErrSecGroupNotFound.WithData(map[string]any{"group": gname})
		}
		if g.GID < RegularGIDMin {
			return nil, errcode.ErrSecGroupProtected.WithData(map[string]any{"group": gname})
		}
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("user_create",
			"将创建新的系统登录用户 "+username, "A new system login user will be created: "+username,
			map[string]any{"username": username})}
		return nil, confirmError(risks, false, false)
	}
	createHome := true
	if req.CreateHome != nil {
		createHome = *req.CreateHome
	}
	args := make([]string, 0, 10)
	if createHome {
		args = append(args, "-m")
	} else {
		args = append(args, "-M")
	}
	args = append(args, "-s", shell)
	if primaryGroup != "" {
		args = append(args, "-g", primaryGroup)
	} else {
		args = append(args, "-U")
	}
	if len(groups) > 0 {
		args = append(args, "-G", strings.Join(groups, ","))
	}
	args = append(args, username)
	out, runErr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "useradd", args...)
	if runErr != nil {
		return nil, secUserOpFailed("useradd", firstLineOf(out, runErr.Error(), 200))
	}
	updatedUsers, rerr := s.readPasswd()
	if rerr != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(rerr.Error(), 200))
	}
	created, ok := findUserByName(updatedUsers, username)
	if !ok {
		return nil, secUserOpFailed("useradd", "useradd 完成但未在 /etc/passwd 中找到新用户")
	}
	detail, derr := s.buildUserDetail(ctx, created)
	if derr != nil {
		return nil, derr
	}
	groupNames := make([]string, 0, len(detail.Groups))
	for _, g := range detail.Groups {
		if !g.Primary {
			groupNames = append(groupNames, g.Name)
		}
	}
	s.recordAudit(ctx, actor, AuditActionSystemUserCreated, ObjectTypeSystemUser, username, map[string]any{
		"username": username, "uid": created.UID, "shell": created.Shell,
		"primaryGroup": primaryGroupName(detail.Groups), "groups": groupNames,
	}, "success")
	return &UserCreateResult{User: *detail}, nil
}

func normalizeGroups(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, g := range in {
		g = strings.TrimSpace(g)
		if g == "" || seen[g] {
			continue
		}
		seen[g] = true
		out = append(out, g)
	}
	return out
}

func primaryGroupName(groups []UserGroupMembership) string {
	for _, g := range groups {
		if g.Primary {
			return g.Name
		}
	}
	return ""
}

// ---------- POST /security/user/delete ----------

// UserDelete POST /security/user/delete（FR-11）：默认保留家目录；删家目录额外确认。
func (s *Service) UserDelete(ctx context.Context, actor *authsvc.Identity, req UserDeleteRequest) (*UserDeleteResult, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || !existingNamePattern.MatchString(username) {
		return nil, invalidParam(fieldErr("username", "用户名不能为空且仅允许字母/数字/._-", "username is required and may contain only letters, digits, . _ -"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeAccount)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	u, ok := findUserByName(users, username)
	if !ok {
		return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": username})
	}
	if !isRegularUID(u.UID) {
		return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": username, "reason": "protected"})
	}
	risks := []map[string]any{riskItemExtra("user_delete",
		"将删除系统用户 "+username, "The system user will be deleted: "+username,
		map[string]any{"username": username})}
	if sessions := s.countUserSessions(ctx, username); sessions > 0 {
		risks = append(risks, riskItemExtra("active_sessions",
			fmt.Sprintf("该用户当前有 %d 个活跃登录会话", sessions),
			fmt.Sprintf("The user currently has %d active login sessions", sessions),
			map[string]any{"count": sessions}))
	}
	needHomeConfirm := false
	if req.RemoveHome {
		risks = append(risks, riskItemExtra("remove_home",
			"将同时删除用户家目录 "+u.Home+"，删除后无法恢复",
			"The home directory "+u.Home+" will also be deleted and cannot be recovered",
			map[string]any{"username": username}))
		if !req.ConfirmRemoveHome {
			needHomeConfirm = true
		}
	}
	if !req.ConfirmDanger || needHomeConfirm {
		return nil, confirmError(risks, false, needHomeConfirm)
	}
	args := []string{}
	if req.RemoveHome {
		args = append(args, "-r")
	}
	args = append(args, username)
	out, runErr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "userdel", args...)
	if runErr != nil {
		return nil, secUserOpFailed("userdel", firstLineOf(out, runErr.Error(), 200))
	}
	s.recordAudit(ctx, actor, AuditActionSystemUserDeleted, ObjectTypeSystemUser, username, map[string]any{
		"username": username, "uid": u.UID, "removeHome": req.RemoveHome,
	}, "success")
	return &UserDeleteResult{Username: username, UID: u.UID, Deleted: true, HomeRemoved: req.RemoveHome}, nil
}

// countUserSessions 统计某用户 who 会话数（尽力而为）。
func (s *Service) countUserSessions(ctx context.Context, username string) int {
	out, err := s.runCmd(ctx, 0, nil, "who")
	if err != nil {
		return 0
	}
	n := 0
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		fields := strings.Fields(strings.TrimSpace(raw))
		if len(fields) >= 2 && fields[1:2][0] != "" && fields[0] == username {
			n++
		}
	}
	return n
}

// ---------- POST /security/user/lock | unlock ----------

// UserLock POST /security/user/lock（FR-12）：锁定普通用户（幂等）。
func (s *Service) UserLock(ctx context.Context, actor *authsvc.Identity, req UserLockRequest) (*UserLockResult, error) {
	return s.userLockUnlock(ctx, actor, req, true)
}

// UserUnlock POST /security/user/unlock（FR-12）：解锁普通用户（幂等）。
func (s *Service) UserUnlock(ctx context.Context, actor *authsvc.Identity, req UserLockRequest) (*UserLockResult, error) {
	return s.userLockUnlock(ctx, actor, req, false)
}

func (s *Service) userLockUnlock(ctx context.Context, actor *authsvc.Identity, req UserLockRequest, lock bool) (*UserLockResult, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || !existingNamePattern.MatchString(username) {
		return nil, invalidParam(fieldErr("username", "用户名不能为空且仅允许字母/数字/._-", "username is required and may contain only letters, digits, . _ -"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeAccount)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	u, ok := findUserByName(users, username)
	if !ok {
		return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": username})
	}
	if !isRegularUID(u.UID) {
		return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": username, "reason": "protected"})
	}
	actionCode := "user_lock"
	actionZh, actionEn := "将锁定系统用户 "+username, "The system user will be locked: "+username
	auditAction := AuditActionSystemUserLocked
	if !lock {
		actionCode = "user_unlock"
		actionZh, actionEn = "将解锁系统用户 "+username, "The system user will be unlocked: "+username
		auditAction = AuditActionSystemUserUnlocked
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra(actionCode, actionZh, actionEn, map[string]any{"username": username})}
		return nil, confirmError(risks, false, false)
	}
	shadow, shadowOK := s.readShadow()
	if !shadowOK {
		return nil, secFileIO("shadow_unavailable", "")
	}
	curLocked := false
	if entry, ok := shadow[username]; ok {
		curLocked = strings.HasPrefix(entry.Password, "!") || strings.HasPrefix(entry.Password, "*")
	}
	if curLocked == lock {
		return &UserLockResult{Username: username, Locked: lock, Changed: false}, nil
	}
	flag := "-L"
	if !lock {
		flag = "-U"
	}
	out, runErr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "usermod", flag, username)
	if runErr != nil {
		return nil, secUserOpFailed("usermod", firstLineOf(out, runErr.Error(), 200))
	}
	s.recordAudit(ctx, actor, auditAction, ObjectTypeSystemUser, username, map[string]any{
		"username": username, "locked": lock,
	}, "success")
	return &UserLockResult{Username: username, Locked: lock, Changed: true}, nil
}

// ---------- POST /security/user/reset-password ----------

// UserResetPassword POST /security/user/reset-password（FR-12）：chpasswd 标准
// 输入（不经 argv/env，不落日志/审计/库，不回显，I-20）。
func (s *Service) UserResetPassword(ctx context.Context, actor *authsvc.Identity, req UserResetPasswordRequest) (*UserResetPasswordResult, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || !existingNamePattern.MatchString(username) {
		return nil, invalidParam(fieldErr("username", "用户名不能为空且仅允许字母/数字/._-", "username is required and may contain only letters, digits, . _ -"))
	}
	if msg := validateNewPassword(req.NewPassword); msg != "" {
		return nil, invalidParam(fieldErr("newPassword", msg, "newPassword is invalid (8-128 characters, no line breaks or NUL, not all whitespace)"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeAccount)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	u, ok := findUserByName(users, username)
	if !ok {
		return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": username})
	}
	if !isRegularUID(u.UID) {
		return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": username, "reason": "protected"})
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("user_reset_password",
			"将重置系统用户 "+username+" 的登录密码", "The login password of system user "+username+" will be reset",
			map[string]any{"username": username})}
		return nil, confirmError(risks, false, false)
	}
	// 密码仅经 stdin 传入 chpasswd（不进 argv/env）。
	stdin := username + ":" + req.NewPassword + "\n"
	out, runErr := s.runCmdStdin(ctx, 0, map[string]string{"LC_ALL": "C"}, "chpasswd", []string{}, stdin)
	if runErr != nil {
		reason := sanitizeWithSecret(firstLineOf(out, runErr.Error(), 200), req.NewPassword, 200)
		return nil, secUserOpFailed("chpasswd", reason)
	}
	s.recordAudit(ctx, actor, AuditActionSystemUserPasswordReset, ObjectTypeSystemUser, username, map[string]any{
		"username": username, "result": "success",
	}, "success")
	return &UserResetPasswordResult{Username: username, PasswordReset: true}, nil
}

// validateNewPassword 校验密码长度（UTF-8 码点 8~128）、不含 CR/LF/NUL、非全空白
// （错误消息不包含密码本身）。
func validateNewPassword(pw string) string {
	if strings.ContainsAny(pw, "\r\n\x00") {
		return "密码不能包含换行或 NUL 字符"
	}
	n := utf8.RuneCountInString(pw)
	if n < PasswordMin || n > PasswordMax {
		return fmt.Sprintf("密码长度须为 %d~%d 个字符", PasswordMin, PasswordMax)
	}
	if strings.TrimSpace(pw) == "" {
		return "密码不能全为空白字符"
	}
	return ""
}

// ---------- 用户组 ----------

// GroupList GET /security/group/list（FR-13）：按 GID 升序；keyword 子串过滤（不分页）。
func (s *Service) GroupList(ctx context.Context, keyword string) (*SecurityGroupListData, error) {
	_ = ctx
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(keyword) > 64 {
		return nil, invalidParam(fieldErr("keyword", "关键字不能超过 64 个字符", "keyword must be at most 64 characters"))
	}
	groups, err := s.readGroup()
	if err != nil {
		return nil, secFileIO("group_unreadable", sanitizeText(err.Error(), 200))
	}
	users, err := s.readPasswd()
	if err != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(err.Error(), 200))
	}
	items := buildGroupItems(groups, users)
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw != "" {
		filtered := make([]SecurityGroupItem, 0, len(items))
		for _, item := range items {
			match := strings.Contains(strings.ToLower(item.Name), kw)
			if !match {
				for _, m := range item.Members {
					if strings.Contains(strings.ToLower(m), kw) {
						match = true
						break
					}
				}
			}
			if match {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	if items == nil {
		items = []SecurityGroupItem{}
	}
	return &SecurityGroupListData{Items: items, Total: len(items), GeneratedAt: s.now()}, nil
}

// buildGroupItems 组装用户组条目（按 GID 升序；members/primaryOf 升序）。
func buildGroupItems(groups []groupEntry, users []passwdEntry) []SecurityGroupItem {
	sorted := append([]groupEntry{}, groups...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].GID != sorted[j].GID {
			return sorted[i].GID < sorted[j].GID
		}
		return sorted[i].Name < sorted[j].Name
	})
	primaryOf := make(map[int][]string)
	for _, u := range users {
		primaryOf[u.GID] = append(primaryOf[u.GID], u.Name)
	}
	out := make([]SecurityGroupItem, 0, len(sorted))
	for _, g := range sorted {
		members := append([]string{}, g.Members...)
		sort.Strings(members)
		po := append([]string{}, primaryOf[g.GID]...)
		sort.Strings(po)
		out = append(out, SecurityGroupItem{
			Name: g.Name, GID: g.GID, Members: members,
			IsSystem: g.GID < RegularGIDMin, PrimaryOf: po,
		})
	}
	return out
}

// GroupCreate POST /security/group/create（FR-13）：仅非系统组。
func (s *Service) GroupCreate(ctx context.Context, actor *authsvc.Identity, req GroupCreateRequest) (*GroupCreateResult, error) {
	groupName := strings.TrimSpace(req.GroupName)
	if !accountNamePattern.MatchString(groupName) {
		return nil, invalidParam(fieldErr("groupName", "组名须以小写字母或下划线开头，仅含小写字母/数字/_/-，最长 32 字符",
			"groupName must start with a lowercase letter or underscore and contain only lowercase letters, digits, _ or - (max 32 chars)"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeAccount)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	groups, err := s.readGroup()
	if err != nil {
		return nil, secFileIO("group_unreadable", sanitizeText(err.Error(), 200))
	}
	users, uerr := s.readPasswd()
	if uerr != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(uerr.Error(), 200))
	}
	if _, exists := findGroupByName(groups, groupName); exists {
		return nil, errcode.ErrSecGroupExists.WithData(map[string]any{"groupName": groupName})
	}
	if _, exists := findUserByName(users, groupName); exists {
		return nil, errcode.ErrSecGroupExists.WithData(map[string]any{"groupName": groupName})
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("group_create",
			"将创建新的系统用户组 "+groupName, "A new system group will be created: "+groupName,
			map[string]any{"groupName": groupName})}
		return nil, confirmError(risks, false, false)
	}
	out, runErr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "groupadd", groupName)
	if runErr != nil {
		return nil, secUserOpFailed("groupadd", firstLineOf(out, runErr.Error(), 200))
	}
	updatedGroups, rerr := s.readGroup()
	if rerr != nil {
		return nil, secFileIO("group_unreadable", sanitizeText(rerr.Error(), 200))
	}
	created, ok := findGroupByName(updatedGroups, groupName)
	if !ok {
		return nil, secUserOpFailed("groupadd", "groupadd 完成但未在 /etc/group 中找到新组")
	}
	if created.GID < RegularGIDMin {
		// 系统 GID 分配 → 尽力回滚并 SEC_031 reason=system_gid_allocated。
		_, _ = s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "groupdel", groupName)
		return nil, secUserOpFailed("groupadd", "system_gid_allocated")
	}
	// 用户列表读取失败按空处理：仅影响新组成员/主组归属展示，不阻断创建结果。
	updatedUsers, _ := s.readPasswd()
	items := buildGroupItems(updatedGroups, updatedUsers)
	var item SecurityGroupItem
	found := false
	for _, it := range items {
		if it.Name == groupName {
			item = it
			found = true
			break
		}
	}
	if !found {
		item = SecurityGroupItem{Name: created.Name, GID: created.GID, Members: []string{}, IsSystem: false, PrimaryOf: []string{}}
	}
	s.recordAudit(ctx, actor, AuditActionSystemGroupCreated, ObjectTypeSystemGroup, groupName, map[string]any{
		"groupName": groupName, "gid": created.GID,
	}, "success")
	return &GroupCreateResult{Group: item}, nil
}

// GroupDelete POST /security/group/delete（FR-13）：无成员且非任何用户主组。
func (s *Service) GroupDelete(ctx context.Context, actor *authsvc.Identity, req GroupDeleteRequest) (*GroupDeleteResult, error) {
	groupName := strings.TrimSpace(req.GroupName)
	if !accountNamePattern.MatchString(groupName) {
		return nil, invalidParam(fieldErr("groupName", "组名非法", "invalid groupName"))
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeAccount)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	groups, err := s.readGroup()
	if err != nil {
		return nil, secFileIO("group_unreadable", sanitizeText(err.Error(), 200))
	}
	users, uerr := s.readPasswd()
	if uerr != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(uerr.Error(), 200))
	}
	g, ok := findGroupByName(groups, groupName)
	if !ok {
		return nil, errcode.ErrSecGroupNotFound.WithData(map[string]any{"group": groupName})
	}
	if g.GID < RegularGIDMin {
		return nil, errcode.ErrSecGroupProtected.WithData(map[string]any{"group": groupName})
	}
	for _, u := range users {
		if u.GID == g.GID {
			return nil, errcode.ErrSecGroupNotEmpty.WithData(map[string]any{"reason": "primary_group", "group": groupName})
		}
	}
	if len(g.Members) > 0 {
		return nil, errcode.ErrSecGroupNotEmpty.WithData(map[string]any{"reason": "not_empty", "group": groupName})
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra("group_delete",
			"将删除系统用户组 "+groupName, "The system group will be deleted: "+groupName,
			map[string]any{"groupName": groupName})}
		return nil, confirmError(risks, false, false)
	}
	out, runErr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "groupdel", groupName)
	if runErr != nil {
		return nil, secUserOpFailed("groupdel", firstLineOf(out, runErr.Error(), 200))
	}
	s.recordAudit(ctx, actor, AuditActionSystemGroupDeleted, ObjectTypeSystemGroup, groupName, map[string]any{
		"groupName": groupName, "gid": g.GID,
	}, "success")
	return &GroupDeleteResult{GroupName: groupName, Deleted: true}, nil
}

// GroupAddMember POST /security/group/add-member（FR-13）：普通用户 + 非系统组；幂等。
func (s *Service) GroupAddMember(ctx context.Context, actor *authsvc.Identity, req GroupMemberRequest) (*GroupMemberResult, error) {
	return s.groupMember(ctx, actor, req, true)
}

// GroupRemoveMember POST /security/group/remove-member（FR-13）：移除主组成员拒绝。
func (s *Service) GroupRemoveMember(ctx context.Context, actor *authsvc.Identity, req GroupMemberRequest) (*GroupMemberResult, error) {
	return s.groupMember(ctx, actor, req, false)
}

func (s *Service) groupMember(ctx context.Context, actor *authsvc.Identity, req GroupMemberRequest, add bool) (*GroupMemberResult, error) {
	groupName := strings.TrimSpace(req.GroupName)
	username := strings.TrimSpace(req.Username)
	var errs []errcode.FieldError
	if !accountNamePattern.MatchString(groupName) {
		errs = append(errs, fieldErr("groupName", "组名非法", "invalid groupName"))
	}
	if username == "" || !existingNamePattern.MatchString(username) {
		errs = append(errs, fieldErr("username", "用户名非法", "invalid username"))
	}
	if len(errs) > 0 {
		return nil, invalidParam(errs...)
	}
	if err := s.checkPlatform(); err != nil {
		return nil, err
	}
	unlock, lerr := s.lockScope(LockScopeAccount)
	if lerr != nil {
		return nil, lerr
	}
	defer unlock()
	groups, err := s.readGroup()
	if err != nil {
		return nil, secFileIO("group_unreadable", sanitizeText(err.Error(), 200))
	}
	users, uerr := s.readPasswd()
	if uerr != nil {
		return nil, secFileIO("passwd_unreadable", sanitizeText(uerr.Error(), 200))
	}
	g, ok := findGroupByName(groups, groupName)
	if !ok {
		return nil, errcode.ErrSecGroupNotFound.WithData(map[string]any{"group": groupName})
	}
	if g.GID < RegularGIDMin {
		return nil, errcode.ErrSecGroupProtected.WithData(map[string]any{"group": groupName})
	}
	u, ok := findUserByName(users, username)
	if !ok {
		return nil, errcode.ErrSecUserNotFound.WithData(map[string]any{"user": username})
	}
	if !isRegularUID(u.UID) {
		return nil, errcode.ErrSecUserProtected.WithData(map[string]any{"user": username, "reason": "protected"})
	}
	codeZh, codeEn := "group_member_add", "group_member_add"
	msgZh, msgEn := "将把用户 "+username+" 加入用户组 "+groupName, "The user "+username+" will be added to group "+groupName
	auditAction := AuditActionSystemGroupMemberAdded
	if !add {
		codeZh, codeEn = "group_member_remove", "group_member_remove"
		msgZh, msgEn = "将把用户 "+username+" 从用户组 "+groupName+" 移除", "The user "+username+" will be removed from group "+groupName
		auditAction = AuditActionSystemGroupMemberRemoved
	}
	if !req.ConfirmDanger {
		risks := []map[string]any{riskItemExtra(codeZh, msgZh, msgEn, map[string]any{"groupName": groupName, "username": username})}
		_ = codeEn
		return nil, confirmError(risks, false, false)
	}
	isMember := containsString(g.Members, username)
	if add && isMember {
		return &GroupMemberResult{GroupName: groupName, Username: username, Changed: false}, nil
	}
	if !add {
		if u.GID == g.GID {
			return nil, errcode.ErrSecGroupNotEmpty.WithData(map[string]any{"reason": "primary_group", "group": groupName})
		}
		if !isMember {
			return &GroupMemberResult{GroupName: groupName, Username: username, Changed: false}, nil
		}
	}
	flag := "-a"
	if !add {
		flag = "-d"
	}
	out, runErr := s.runCmd(ctx, 0, map[string]string{"LC_ALL": "C"}, "gpasswd", flag, username, groupName)
	if runErr != nil {
		return nil, secUserOpFailed("gpasswd", firstLineOf(out, runErr.Error(), 200))
	}
	s.recordAudit(ctx, actor, auditAction, ObjectTypeSystemGroup, groupName, map[string]any{
		"groupName": groupName, "username": username,
	}, "success")
	return &GroupMemberResult{GroupName: groupName, Username: username, Changed: true}, nil
}

// ---------- 辅助 ----------

// groupNameByGID 组名解析（未知返回空）。
func groupNameByGID(groups []groupEntry, gid int) string {
	if g, ok := findGroupByGID(groups, gid); ok {
		return g.Name
	}
	return ""
}

// uidGIDOfUser 取用户 uid 与主组 gid。
func uidGIDOfUser(u passwdEntry) (int, int) { return u.UID, u.GID }
