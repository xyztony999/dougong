package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// v2.12 角色与权限管理服务（api-account-auth.md v2.12 §B，D-15~D-20）：
// 角色列表/权限目录/角色创建·编辑·删除（与审计同事务 I-05）；有效权限集
// 逐请求解析（内置 admin 通配 / readonly 17 查看键 / 自定义角色权限集合；
// 角色缺失失败关闭）。

const (
	// MaxCustomRoles 自定义角色数量上限（D-15/I-19）。
	MaxCustomRoles = 50
	// RoleNameMin/Max 角色名称长度（2~32 字符）。
	RoleNameMin = 2
	RoleNameMax = 32
	// RoleDescriptionMax 角色说明长度上限。
	RoleDescriptionMax = 128
)

// userProfile 用户有效角色解析结论。
type userProfile struct {
	RoleCode    string
	RoleName    string
	Permissions []string
	RoleID      *int64
	Builtin     bool
}

// resolveUserProfile 逐请求解析用户有效角色与权限集（D-18 失败关闭：角色缺失
// 有效权限集为空，记运行日志，不降级为只读或 admin）。
func (s *Service) resolveUserProfile(ctx context.Context, roles *storeauth.RoleRepo, u storeauth.User) (userProfile, error) {
	lang := i18n.FromContext(ctx)
	if u.CustomRoleID == nil {
		switch u.Role {
		case RoleAdmin, RoleReadonly:
			return userProfile{
				RoleCode:    u.Role,
				RoleName:    BuiltinRoleName(u.Role, lang),
				Permissions: BuiltinPermissions(u.Role),
				Builtin:     true,
			}, nil
		default:
			return userProfile{RoleCode: u.Role, RoleName: u.Role, Permissions: []string{}}, nil
		}
	}
	role, err := roles.GetByID(ctx, *u.CustomRoleID)
	if errors.Is(err, sql.ErrNoRows) {
		slog.WarnContext(ctx, "auth: custom role missing, fail-closed empty permissions",
			"userId", u.ID, "roleId", *u.CustomRoleID)
		code := fmt.Sprintf("custom-%d", *u.CustomRoleID)
		id := *u.CustomRoleID
		return userProfile{RoleCode: code, RoleName: code, Permissions: []string{}, RoleID: &id}, nil
	}
	if err != nil {
		return userProfile{}, fmt.Errorf("auth: resolve custom role %d: %w", *u.CustomRoleID, err)
	}
	perms := NormalizeRolePermissions(role.Permissions)
	if perms == nil {
		perms = []string{}
	}
	id := role.ID
	name := role.Name
	if name == "" {
		name = role.Code
	}
	return userProfile{RoleCode: role.Code, RoleName: name, Permissions: perms, RoleID: &id}, nil
}

func roleItemOf(ctx context.Context, role storeauth.Role, userCount int64) RoleItem {
	id := role.ID
	created := formatTS(role.CreatedAt)
	updated := formatTS(role.UpdatedAt)
	perms := NormalizeRolePermissions(role.Permissions)
	if perms == nil {
		perms = []string{}
	}
	return RoleItem{
		ID: &id, Code: role.Code, Name: role.Name, Description: role.Description,
		Builtin: false, Permissions: perms, UserCount: userCount,
		CreatedAt: &created, UpdatedAt: &updated,
	}
}

func builtinRoleItem(ctx context.Context, roleCode string, userCount int64) RoleItem {
	lang := i18n.FromContext(ctx)
	desc := i18n.T(ctx, "拥有全部权限", "Full access")
	if roleCode == RoleReadonly {
		desc = i18n.T(ctx, "仅查看权限", "View-only access")
	}
	perms := BuiltinPermissions(roleCode)
	if perms == nil {
		perms = []string{}
	}
	return RoleItem{
		Code: roleCode, Name: BuiltinRoleName(roleCode, lang), Description: desc,
		Builtin: true, Permissions: perms, UserCount: userCount,
		ID: nil, CreatedAt: nil, UpdatedAt: nil,
	}
}

// ListRoles GET /auth/role/list（查看类不写审计）：内置在前、自定义按 id 升序。
func (s *Service) ListRoles(ctx context.Context) (*RoleListData, error) {
	adminCount, err := s.st.Users().CountBuiltinRole(ctx, RoleAdmin)
	if err != nil {
		return nil, fmt.Errorf("auth: count builtin admins: %w", err)
	}
	roCount, err := s.st.Users().CountBuiltinRole(ctx, RoleReadonly)
	if err != nil {
		return nil, fmt.Errorf("auth: count builtin readonly: %w", err)
	}
	roles, err := s.st.Roles().List(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth: list roles: %w", err)
	}
	items := make([]RoleItem, 0, len(roles)+2)
	items = append(items, builtinRoleItem(ctx, RoleAdmin, adminCount), builtinRoleItem(ctx, RoleReadonly, roCount))
	for _, role := range roles {
		count, cerr := s.st.Roles().CountUsers(ctx, role.ID)
		if cerr != nil {
			return nil, fmt.Errorf("auth: count role users: %w", cerr)
		}
		items = append(items, roleItemOf(ctx, role, count))
	}
	return &RoleListData{Items: items, Total: len(items), GeneratedAt: formatTS(s.now())}, nil
}

// ListPermissions GET /auth/permission/list：编译期权限目录（42 键，双语；v2.14）。
func (s *Service) ListPermissions(ctx context.Context) (*PermissionListData, error) {
	_ = ctx
	groups := make([]PermissionGroupItem, 0, len(permissionGroups))
	for _, g := range permissionGroups {
		groups = append(groups, PermissionGroupItem{
			Key: g.Key, Name: LocalizedText{Zh: g.NameZh, En: g.NameEn},
		})
	}
	items := make([]PermissionListItem, 0, len(permissionCatalog))
	for _, p := range permissionCatalog {
		implies := p.Implies
		if implies == nil {
			implies = []string{}
		}
		items = append(items, PermissionListItem{
			Code: p.Code, Group: p.Group,
			Name:        LocalizedText{Zh: p.NameZh, En: p.NameEn},
			Description: LocalizedText{Zh: p.DescZh, En: p.DescEn},
			Category:    p.Category, Reserved: p.Reserved, Implies: implies,
		})
	}
	return &PermissionListData{Groups: groups, Items: items, Total: len(items), GeneratedAt: formatTS(s.now())}, nil
}

func validateRoleName(ctx context.Context, name string) (string, *errcode.FieldError) {
	trimmed := strings.TrimSpace(name)
	n := utf8.RuneCountInString(trimmed)
	if n < RoleNameMin || n > RoleNameMax {
		fe := errcode.Field("name",
			fmt.Sprintf("角色名称须为 %d~%d 个字符", RoleNameMin, RoleNameMax),
			fmt.Sprintf("Role name must be %d-%d characters", RoleNameMin, RoleNameMax))
		return "", &fe
	}
	return trimmed, nil
}

func validateRoleDescription(ctx context.Context, desc string) *errcode.FieldError {
	if utf8.RuneCountInString(desc) > RoleDescriptionMax {
		fe := errcode.Field("description",
			fmt.Sprintf("角色说明不能超过 %d 个字符", RoleDescriptionMax),
			fmt.Sprintf("Role description cannot exceed %d characters", RoleDescriptionMax))
		return &fe
	}
	return nil
}

func builtinNameConflict(name string) bool {
	for _, n := range BuiltinRoleDisplayNames() {
		if strings.EqualFold(strings.TrimSpace(n), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

// CreateRole POST /auth/role/create（admin+CSRF）：校验 → 同事务 INSERT + 审计。
func (s *Service) CreateRole(ctx context.Context, actor *Identity, req RoleCreateRequest) (*RoleResponseData, error) {
	now := s.now()
	var fields []errcode.FieldError
	name, nameFE := validateRoleName(ctx, req.Name)
	if nameFE != nil {
		fields = append(fields, *nameFE)
	}
	if fe := validateRoleDescription(ctx, req.Description); fe != nil {
		fields = append(fields, *fe)
	}
	perms, permFE := NormalizePermissionSet(req.Permissions)
	if permFE != nil {
		fields = append(fields, *permFE)
	}
	if len(fields) > 0 {
		return nil, invalid(fields...)
	}
	var created storeauth.Role
	err := s.withTx(ctx, func(tx *storeauth.TxStore) error {
		if builtinNameConflict(name) {
			return errcode.ErrRoleNameTaken.WithData(map[string]any{"name": name})
		}
		exists, err := tx.Roles().NameExists(ctx, name, 0)
		if err != nil {
			return fmt.Errorf("create role name check: %w", err)
		}
		if exists {
			return errcode.ErrRoleNameTaken.WithData(map[string]any{"name": name})
		}
		count, err := tx.Roles().Count(ctx)
		if err != nil {
			return fmt.Errorf("create role count: %w", err)
		}
		if count >= MaxCustomRoles {
			return errcode.ErrRoleLimitReached
		}
		created, err = tx.Roles().Create(ctx, storeauth.Role{
			Name: name, Description: req.Description, Permissions: perms,
			CreatedBy: actorNameOf(actor),
		}, now)
		if err != nil {
			return fmt.Errorf("create role: %w", err)
		}
		entry := actorEntry(actor, audit.CategoryChange, audit.ActionRoleCreated,
			audit.ObjectTypeRole, created.Code)
		entry.Detail = map[string]any{
			"roleCode": created.Code, "name": created.Name, "permissions": created.Permissions,
		}
		if err := tx.Audit().Append(ctx, entry, now); err != nil {
			return fmt.Errorf("audit role_created: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &RoleResponseData{Role: roleItemOf(ctx, created, 0)}, nil
}

func actorNameOf(actor *Identity) string {
	if actor == nil {
		return "unknown"
	}
	return actor.Username
}

// UpdateRole POST /auth/role/update（admin+CSRF）：无任何变化 → 不写审计直接
// 返回当前角色（幂等）；权限变化对在线用户下一次请求即生效（D-18）。
func (s *Service) UpdateRole(ctx context.Context, actor *Identity, req RoleUpdateRequest) (*RoleResponseData, error) {
	now := s.now()
	if req.RoleID <= 0 {
		return nil, invalid(errcode.Field("roleId", "roleId 必填且须为正整数", "roleId is required and must be a positive integer"))
	}
	if req.Name == nil && req.Description == nil && req.Permissions == nil {
		return nil, invalid(errcode.Field("body", "至少提供 name、description、permissions 之一",
			"Provide at least one of name, description, permissions"))
	}
	var fields []errcode.FieldError
	var newName string
	if req.Name != nil {
		n, fe := validateRoleName(ctx, *req.Name)
		if fe != nil {
			fields = append(fields, *fe)
		}
		newName = n
	}
	if req.Description != nil {
		if fe := validateRoleDescription(ctx, *req.Description); fe != nil {
			fields = append(fields, *fe)
		}
	}
	var newPerms []string
	if req.Permissions != nil {
		p, fe := NormalizePermissionSet(*req.Permissions)
		if fe != nil {
			fields = append(fields, *fe)
		}
		newPerms = p
	}
	if len(fields) > 0 {
		return nil, invalid(fields...)
	}
	var result storeauth.Role
	var userCount int64
	err := s.withTx(ctx, func(tx *storeauth.TxStore) error {
		role, err := tx.Roles().GetByID(ctx, req.RoleID)
		if errors.Is(err, sql.ErrNoRows) {
			return errcode.ErrRoleNotFound.WithData(map[string]any{"roleId": req.RoleID})
		}
		if err != nil {
			return fmt.Errorf("update role get: %w", err)
		}
		if role.Code == RoleAdmin || role.Code == RoleReadonly {
			return errcode.ErrRoleBuiltinImmutable.WithData(map[string]any{"roleCode": role.Code})
		}
		oldPerms := NormalizeRolePermissions(role.Permissions)
		nameChanged := false
		next := role
		if req.Name != nil {
			if newName != role.Name {
				nameChanged = true
				next.Name = newName
			}
		}
		if req.Description != nil {
			next.Description = *req.Description
		}
		permChanged := false
		if req.Permissions != nil {
			if !sameStringSlice(oldPerms, newPerms) {
				permChanged = true
				next.Permissions = newPerms
			}
		}
		descriptionChanged := req.Description != nil && *req.Description != role.Description
		if nameChanged {
			if builtinNameConflict(next.Name) {
				return errcode.ErrRoleNameTaken.WithData(map[string]any{"name": next.Name})
			}
			exists, nerr := tx.Roles().NameExists(ctx, next.Name, role.ID)
			if nerr != nil {
				return fmt.Errorf("update role name check: %w", nerr)
			}
			if exists {
				return errcode.ErrRoleNameTaken.WithData(map[string]any{"name": next.Name})
			}
		}
		if !nameChanged && !descriptionChanged && !permChanged {
			result = role
			userCount, err = tx.Roles().CountUsers(ctx, role.ID)
			return err
		}
		if err := tx.Roles().Update(ctx, next, now); err != nil {
			return fmt.Errorf("update role: %w", err)
		}
		next.UpdatedAt = now
		added, removed := diffPermissions(oldPerms, next.Permissions)
		entry := actorEntry(actor, audit.CategoryChange, audit.ActionRoleUpdated,
			audit.ObjectTypeRole, role.Code)
		detail := map[string]any{
			"roleCode": role.Code, "name": next.Name,
			"permissionsAdded": added, "permissionsRemoved": removed,
		}
		if nameChanged {
			detail["nameBefore"] = role.Name
		}
		entry.Detail = detail
		if err := tx.Audit().Append(ctx, entry, now); err != nil {
			return fmt.Errorf("audit role_updated: %w", err)
		}
		result = next
		userCount, err = tx.Roles().CountUsers(ctx, role.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &RoleResponseData{Role: roleItemOf(ctx, result, userCount)}, nil
}

func sameStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func diffPermissions(oldPerms, newPerms []string) (added, removed []string) {
	oldSet := make(map[string]bool, len(oldPerms))
	for _, p := range oldPerms {
		oldSet[p] = true
	}
	newSet := make(map[string]bool, len(newPerms))
	for _, p := range newPerms {
		newSet[p] = true
	}
	added = []string{}
	removed = []string{}
	for _, p := range newPerms {
		if !oldSet[p] {
			added = append(added, p)
		}
	}
	for _, p := range oldPerms {
		if !newSet[p] {
			removed = append(removed, p)
		}
	}
	return added, removed
}

// DeleteRole POST /auth/role/delete（admin+CSRF）：内置不可删（AUTH_020）→
// 使用人数 >0 拒绝（AUTH_021）→ 同事务 DELETE + 审计 role_deleted。
func (s *Service) DeleteRole(ctx context.Context, actor *Identity, roleID int64) (*RoleDeleteData, error) {
	now := s.now()
	if roleID <= 0 {
		return nil, invalid(errcode.Field("roleId", "roleId 必填且须为正整数", "roleId is required and must be a positive integer"))
	}
	var roleCode string
	err := s.withTx(ctx, func(tx *storeauth.TxStore) error {
		role, err := tx.Roles().GetByID(ctx, roleID)
		if errors.Is(err, sql.ErrNoRows) {
			return errcode.ErrRoleNotFound.WithData(map[string]any{"roleId": roleID})
		}
		if err != nil {
			return fmt.Errorf("delete role get: %w", err)
		}
		if role.Code == RoleAdmin || role.Code == RoleReadonly {
			return errcode.ErrRoleBuiltinImmutable.WithData(map[string]any{"roleCode": role.Code})
		}
		count, err := tx.Roles().CountUsers(ctx, role.ID)
		if err != nil {
			return fmt.Errorf("delete role count users: %w", err)
		}
		if count > 0 {
			return errcode.ErrRoleInUse.WithData(map[string]any{
				"roleCode": role.Code, "userCount": count})
		}
		if err := tx.Roles().Delete(ctx, role.ID); err != nil {
			return fmt.Errorf("delete role: %w", err)
		}
		entry := actorEntry(actor, audit.CategoryChange, audit.ActionRoleDeleted,
			audit.ObjectTypeRole, role.Code)
		entry.Detail = map[string]any{"roleCode": role.Code, "name": role.Name, "userCount": 0}
		if err := tx.Audit().Append(ctx, entry, now); err != nil {
			return fmt.Errorf("audit role_deleted: %w", err)
		}
		roleCode = role.Code
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &RoleDeleteData{Deleted: true, RoleCode: roleCode}, nil
}

// formatTS 统一 RFC3339 UTC 时间串。
func formatTS(t time.Time) string { return t.UTC().Format(time.RFC3339) }
