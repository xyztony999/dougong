package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// roles_test.go 覆盖 v2.12 角色与权限管理（api-account-auth.md v2.12）：
// 权限目录 42 键（v2.14）/ 内置角色权限 / 角色 CRUD 校验与审计 / 用户角色指派 /
// 有效权限集逐请求解析与失败关闭。

func wantSym(t *testing.T, err error, sym string) *errcode.Error {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Symbol() != sym {
		t.Fatalf("err = %v, want %s", err, sym)
	}
	return ec
}

func fieldOfErr(t *testing.T, err error) string {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("err = %v not errcode", err)
	}
	vd, ok := ec.Data().(errcode.ValidationData)
	if !ok || len(vd.Fields) == 0 {
		t.Fatalf("err data = %#v (want ValidationData)", ec.Data())
	}
	return vd.Fields[0].Field
}

func TestPermissionCatalogShape(t *testing.T) {
	catalog := PermissionCatalog()
	if len(catalog) != 42 {
		t.Fatalf("catalog len = %d, want 42", len(catalog))
	}
	counts := map[string]int{}
	reserved := 0
	seen := map[string]bool{}
	for _, p := range catalog {
		if seen[p.Code] {
			t.Fatalf("duplicate permission %s", p.Code)
		}
		seen[p.Code] = true
		counts[p.Category]++
		if p.Reserved {
			reserved++
		}
		if p.NameZh == "" || p.NameEn == "" || p.DescZh == "" || p.DescEn == "" || p.Group == "" {
			t.Fatalf("incomplete permission %+v", p)
		}
		for _, imp := range p.Implies {
			if _, ok := PermissionDefOf(imp); !ok {
				t.Fatalf("implies unknown %s from %s", imp, p.Code)
			}
		}
	}
	if counts[PermCategoryView] != 17 || counts[PermCategoryManage] != 16 || counts[PermCategorySensitive] != 9 {
		t.Fatalf("category counts = %+v, want 17/16/9", counts)
	}
	if reserved != 7 {
		t.Fatalf("reserved = %d, want 7", reserved)
	}
	for _, code := range []string{"panel.update", "account.user.manage", "account.role.manage",
		"account.audit.export", "site.cert_export", "terminal.use", "dbtools.access"} {
		p, ok := PermissionDefOf(code)
		if !ok || !p.Reserved {
			t.Fatalf("%s must be reserved: %+v ok=%v", code, p, ok)
		}
	}
	if got := BuiltinPermissions(RoleAdmin); len(got) != 42 {
		t.Fatalf("admin perms = %d", len(got))
	}
	ro := BuiltinPermissions(RoleReadonly)
	if len(ro) != 17 {
		t.Fatalf("readonly perms = %d", len(ro))
	}
	for _, code := range ro {
		if p, _ := PermissionDefOf(code); p.Category != PermCategoryView {
			t.Fatalf("readonly permission %s not view", code)
		}
	}
	// 名称双语与分组齐备（17 组；v2.14 +security）。
	if len(PermissionGroupList()) != 17 {
		t.Fatalf("groups = %d", len(PermissionGroupList()))
	}
}

func TestRoleCreateUpdateDeleteAndAudit(t *testing.T) {
	svc, repo, _ := newTestService(t)
	ctx := context.Background()
	_, id := bootstrapAdmin(t, svc, "admin", "admin12345")

	// 创建：自动补齐蕴含 + 按目录序规范化。
	res, err := svc.CreateRole(ctx, id, RoleCreateRequest{
		Name: " 运维 ", Description: "运维角色", Permissions: []string{"site.manage"},
	})
	if err != nil {
		t.Fatalf("create role: %v", err)
	}
	role := res.Role
	if role.ID == nil || *role.ID != 1 || role.Code != "custom-1" || role.Name != "运维" ||
		role.Builtin || role.UserCount != 0 || role.CreatedAt == nil || role.UpdatedAt == nil {
		t.Fatalf("role = %+v", role)
	}
	if strings.Join(role.Permissions, ",") != "site.view,site.manage" {
		t.Fatalf("normalized perms = %v", role.Permissions)
	}
	// 审计：role_created object_type=role detail 含 roleCode/name/permissions。
	records, _, err := svc.auditsQueryForTest(t, repo)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range records {
		if r.Action == "role_created" && r.ObjectType == "role" && r.ObjectID != nil && *r.ObjectID == "custom-1" &&
			strings.Contains(deref(r.Detail), `"roleCode":"custom-1"`) &&
			strings.Contains(deref(r.Detail), `"permissions":["site.view","site.manage"]`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("role_created audit missing: %+v", records)
	}
	// 名称唯一（大小写不敏感）+ 内置角色名占用。
	if _, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "运维", Permissions: []string{"env.view"}}); wantSym(t, err, "AUTH_022") == nil {
		t.Fatal("unreachable")
	}
	if _, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "admin", Permissions: []string{"env.view"}}); err == nil {
		t.Fatal("unexpected duplicate? admin code not in builtin display names")
	} else if wantSym(t, err, "AUTH_022") == nil {
		t.Fatal("unreachable")
	}
	if _, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "管理员", Permissions: []string{"env.view"}}); wantSym(t, err, "AUTH_022") == nil {
		t.Fatal("unreachable")
	}
	// 字段级校验：名称/说明/权限（空/未知/保留）。
	if err := func() error {
		_, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "x", Permissions: []string{"env.view"}})
		return err
	}(); fieldOfErr(t, err) != "name" {
		t.Fatalf("short name err = %v", err)
	}
	if err := func() error {
		_, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "ok", Description: strings.Repeat("a", 129), Permissions: []string{"env.view"}})
		return err
	}(); fieldOfErr(t, err) != "description" {
		t.Fatalf("long desc err = %v", err)
	}
	for _, perms := range [][]string{
		{}, {"no.such"}, {"site.cert_export"}, {"panel.update"}, {"custom"},
	} {
		if err := func() error {
			_, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "okname", Permissions: perms})
			return err
		}(); fieldOfErr(t, err) != "permissions" {
			t.Fatalf("perms %v err = %v", perms, err)
		}
	}
	// 更新：权限差集 + 名称变更 + 审计。
	if _, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "FileOps", Permissions: []string{"file.view"}}); err != nil {
		t.Fatalf("create second: %v", err)
	}
	// 对 custom-1 改权限为 file.manage（补齐 file.view）：added file.view/file.manage, removed site.manage/site.view。
	newPerms := []string{"file.manage"}
	newName := "运维二组"
	upd, err := svc.UpdateRole(ctx, id, RoleUpdateRequest{RoleID: 1, Name: &newName, Permissions: &newPerms})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if upd.Role.Name != "运维二组" || strings.Join(upd.Role.Permissions, ",") != "file.view,file.manage" {
		t.Fatalf("updated = %+v", upd.Role)
	}
	records, _, _ = svc.auditsQueryForTest(t, repo)
	found = false
	for _, r := range records {
		if r.Action == "role_updated" && strings.Contains(deref(r.Detail), `"permissionsAdded":["file.view","file.manage"]`) &&
			strings.Contains(deref(r.Detail), `"permissionsRemoved":["site.view","site.manage"]`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("role_updated audit diff missing: %+v", records)
	}
	// 无变化编辑：幂等不写审计。
	before := len(records)
	upd2, err := svc.UpdateRole(ctx, id, RoleUpdateRequest{RoleID: 1, Permissions: &newPerms})
	if err != nil || upd2.Role.Name != "运维二组" {
		t.Fatalf("idempotent update = %+v err=%v", upd2, err)
	}
	records, _, _ = svc.auditsQueryForTest(t, repo)
	if len(records) != before {
		t.Fatalf("no-op edit must not audit: before=%d after=%d", before, len(records))
	}
	// 更新不存在角色 / 缺 roleId / 无字段。
	if _, err := svc.UpdateRole(ctx, id, RoleUpdateRequest{RoleID: 999, Name: &newName}); wantSym(t, err, "AUTH_019") == nil {
		t.Fatal("unreachable")
	}
	if err := func() error {
		_, err := svc.UpdateRole(ctx, id, RoleUpdateRequest{})
		return err
	}(); fieldOfErr(t, err) != "roleId" {
		t.Fatalf("missing roleId err = %v", err)
	}
	// 名称改为已占用（case-insensitive）→ AUTH_022。
	dupName := "fileops"
	if _, err := svc.UpdateRole(ctx, id, RoleUpdateRequest{RoleID: 1, Name: &dupName}); wantSym(t, err, "AUTH_022") == nil {
		t.Fatal("unreachable")
	}

	// 用户指派自定义角色：custom-1（file.view+file.manage）。
	created, err := svc.CreateUser(ctx, id, CreateUserRequest{Username: "ops1", Password: "ops123456", Role: "custom-1"})
	if err != nil {
		t.Fatalf("create custom user: %v", err)
	}
	if created.Role != "custom-1" || created.RoleName != "运维二组" {
		t.Fatalf("created user = %+v", created)
	}
	u, err := repo.Users().GetByUsername(ctx, "ops1")
	if err != nil || u.Role != RoleReadonly || u.CustomRoleID == nil || *u.CustomRoleID != 1 {
		t.Fatalf("stored user = %+v err=%v", u, err)
	}
	// 列表：role/roleName/roleId 与权限同源。
	users, err := svc.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range users {
		if it.Username == "ops1" {
			if it.Role != "custom-1" || it.RoleName != "运维二组" || it.RoleID == nil || *it.RoleID != 1 {
				t.Fatalf("user list item = %+v", it)
			}
		}
	}
	// 创建用户时角色不存在 → AUTH_012 field=role。
	_, err = svc.CreateUser(ctx, id, CreateUserRequest{Username: "ghost1", Password: "ghost12345", Role: "custom-999"})
	if fieldOfErr(t, err) != "role" {
		t.Fatalf("unknown role err = %v", err)
	}

	// 登录：user 摘要 +roleName +permissions（自定义角色权限集合）。
	out, err := svc.Login(ctx, LoginRequest{Username: "ops1", Password: "ops123456"}, RequestMeta{})
	if err != nil || out.Session == nil {
		t.Fatalf("login: %v", err)
	}
	if out.Session.User.Role != "custom-1" || out.Session.User.RoleName != "运维二组" ||
		strings.Join(out.Session.User.Permissions, ",") != "file.view,file.manage" {
		t.Fatalf("login user = %+v", out.Session.User)
	}
	// VerifyToken / VerifyWs：有效角色 code + Has 判定。
	ident, err := svc.VerifyToken(ctx, out.Session.RawToken)
	if err != nil {
		t.Fatal(err)
	}
	if ident.Role != "custom-1" || ident.RoleName != "运维二组" || !ident.Has("file.manage") ||
		ident.Has("file.download") || ident.Has("firewall.view") || ident.Has("account.role.manage") {
		t.Fatalf("identity = %+v", ident)
	}
	uid, wsRole, err := svc.VerifyWs(ctx, out.Session.RawToken)
	if err != nil || uid != u.ID || wsRole != "custom-1" {
		t.Fatalf("verify ws = %d %q %v", uid, wsRole, err)
	}
	// 权限变更下一次请求即生效（D-18 不强制下线）。
	fwPerm := []string{"firewall.view"}
	if _, err := svc.UpdateRole(ctx, id, RoleUpdateRequest{RoleID: 1, Permissions: &fwPerm}); err != nil {
		t.Fatalf("update perms: %v", err)
	}
	ident2, err := svc.VerifyToken(ctx, out.Session.RawToken)
	if err != nil || !ident2.Has("firewall.view") || ident2.Has("file.view") {
		t.Fatalf("permission change not immediate: %+v err=%v", ident2, err)
	}

	// 删除被引用角色 → AUTH_021 data={roleCode,userCount}。
	delErr := func() error { _, err := svc.DeleteRole(ctx, id, 1); return err }()
	var ec *errcode.Error
	if !errors.As(delErr, &ec) || ec.Symbol() != "AUTH_021" {
		t.Fatalf("delete in-use = %v", delErr)
	}
	if dm, ok := ec.Data().(map[string]any); !ok || dm["roleCode"] != "custom-1" || dm["userCount"].(int64) != 1 {
		t.Fatalf("AUTH_021 data = %#v", ec.Data())
	}
	// 删除用户后角色可删；审计 role_deleted。
	if err := svc.DeleteUser(ctx, id, u.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	del, err := svc.DeleteRole(ctx, id, 1)
	if err != nil || !del.Deleted || del.RoleCode != "custom-1" {
		t.Fatalf("delete role = %+v err=%v", del, err)
	}
	records, _, _ = svc.auditsQueryForTest(t, repo)
	found = false
	for _, r := range records {
		if r.Action == "role_deleted" && r.ObjectType == "role" &&
			strings.Contains(deref(r.Detail), `"roleCode":"custom-1"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("role_deleted audit missing: %+v", records)
	}
	if _, err := svc.DeleteRole(ctx, id, 1); wantSym(t, err, "AUTH_019") == nil {
		t.Fatal("unreachable")
	}

	// 上限 50：直接仓储插入至 50 后 CreateRole → AUTH_023。
	for i := 0; i < MaxCustomRoles; i++ {
		if _, err := repo.Roles().Create(ctx, storeauth.Role{
			Name: "r" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Permissions: []string{"env.view"},
			CreatedBy: "admin",
		}, time.Now()); err != nil {
			t.Fatalf("seed role %d: %v", i, err)
		}
	}
	if _, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "overflow", Permissions: []string{"env.view"}}); wantSym(t, err, "AUTH_023") == nil {
		t.Fatal("unreachable")
	}
}

func TestRoleFailClosedAndList(t *testing.T) {
	svc, repo, clk := newTestService(t)
	ctx := context.Background()
	issued, id := bootstrapAdmin(t, svc, "admin", "admin12345")
	if issued.User.Role != RoleAdmin || issued.User.RoleName == "" || len(issued.User.Permissions) != 42 {
		t.Fatalf("admin login user = %+v", issued.User)
	}
	// 角色缺失失败关闭：custom_role_id 指向不存在行 → 空权限集。
	missingID := int64(999)
	prof, err := svc.resolveUserProfile(ctx, repo.Roles(), storeauth.User{
		ID: 7, Username: "ghost", Role: RoleReadonly, CustomRoleID: &missingID,
	})
	if err != nil || prof.RoleCode != "custom-999" || len(prof.Permissions) != 0 {
		t.Fatalf("fail-closed profile = %+v err=%v", prof, err)
	}
	ident := &Identity{UserID: 7, Role: "custom-999", Permissions: prof.Permissions}
	if ident.Has("panel.view") || ident.Has("env.view") || ident.Has("firewall.manage") {
		t.Fatalf("fail-closed identity must deny all")
	}
	// 内置 admin 通配；手动构造 readonly（Permissions nil）回退 17 查看键。
	adminID := &Identity{UserID: 1, Role: RoleAdmin}
	if !adminID.Has("terminal.use") || !adminID.Has("site.cert_export") {
		t.Fatal("admin wildcard must allow reserved")
	}
	roID := &Identity{UserID: 2, Role: RoleReadonly}
	if !roID.Has("env.view") || roID.Has("env.manage") {
		t.Fatal("readonly fallback permissions wrong")
	}

	// LIST：内置在前（admin/readonly），自定义按 id 升序，含 userCount 与权限全集。
	if _, err := svc.CreateRole(ctx, id, RoleCreateRequest{Name: "Custom", Permissions: []string{"env.view"}}); err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != 3 || list.Items[0].Code != "admin" || !list.Items[0].Builtin ||
		list.Items[0].ID != nil || len(list.Items[0].Permissions) != 42 || list.Items[0].UserCount != 1 {
		t.Fatalf("admin list item = %+v", list.Items[0])
	}
	if list.Items[1].Code != "readonly" || len(list.Items[1].Permissions) != 17 || list.Items[1].UserCount != 0 {
		t.Fatalf("readonly list item = %+v", list.Items[1])
	}
	if list.Items[2].Code != "custom-1" || list.Items[2].ID == nil || list.Items[2].UserCount != 0 {
		t.Fatalf("custom list item = %+v", list.Items[2])
	}
	// 权限目录响应：42 键 + 17 组 + 双语对象。
	perms, err := svc.ListPermissions(ctx)
	if err != nil || perms.Total != 42 || len(perms.Groups) != 17 ||
		perms.Items[0].Code != "panel.view" || perms.Items[0].Name.En == "" {
		t.Fatalf("permission list = %+v err=%v", perms, err)
	}
	_ = clk
}

// auditsQueryForTest 走真实审计查询仓储断言审计落库。
func (s *Service) auditsQueryForTest(t *testing.T, repo *storeauth.Store) ([]storeauth.AuditRecord, int64, error) {
	t.Helper()
	return repo.Audit().Search(context.Background(), storeauth.AuditCondition{}, 0, 1000)
}
