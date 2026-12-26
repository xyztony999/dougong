package panel

import (
	"testing"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// menu_perm_test.go 覆盖 v2.12 菜单权限过滤（D-19）：MenuItem.Permission +
// MenuRegistry.Tree(identity) 按有效权限过滤；无 Permission 旧项回退 Visibility；
// 内置 admin/readonly 菜单与现状一致；自定义角色仅见其查看权限模块。

func TestMenuPermissionFiltering(t *testing.T) {
	svc, _ := newTestService(t)
	both := []string{storeauth.RoleAdmin, storeauth.RoleReadonly}
	svc.Menus().Register(
		MenuItem{Key: "sites", Title: "网站", Path: "/sites", Order: 10, Permission: authsvc.PermSiteView, Visibility: both},
		MenuItem{Key: "firewall", Title: "防火墙", Path: "/firewall", Order: 20, Permission: authsvc.PermFirewallView, Visibility: both},
		MenuItem{Key: "roles", Title: "角色", Path: "/roles", Order: 30, Permission: authsvc.PermAccountRoleManage, Visibility: both},
		MenuItem{Key: "user-security", Title: "用户与安全", Path: "", Order: 5, Visibility: both,
			Children: []MenuItem{
				{Key: "users", Title: "用户", Path: "/users", Order: 1, Permission: authsvc.PermAccountUserView, Visibility: both},
				{Key: "profile", Title: "个人", Path: "/profile", Order: 2, Visibility: both},
			}},
		MenuItem{Key: "legacy-admin", Title: "旧管理项", Path: "/legacy", Order: 40, Visibility: []string{storeauth.RoleAdmin}},
	)

	// admin：全量（含 admin 专属与保留权限菜单）。
	admin := svc.MenuListFor(storeauth.RoleAdmin, nil)
	if len(admin) != 5 {
		t.Fatalf("admin menu count = %d: %+v", len(admin), admin)
	}
	// readonly：15 查看键 → 可见 sites/firewall/用户分组（profile 自助可见）；roles 与旧管理项不可见。
	ro := svc.MenuListFor(storeauth.RoleReadonly, authsvc.ReadonlyPermissions())
	names := menuKeys(ro)
	if names != "user-security,sites,firewall" {
		t.Fatalf("readonly menu = %s", names)
	}
	if len(ro[0].Children) != 2 {
		t.Fatalf("readonly children = %+v", ro[0].Children)
	}
	// 旧 Tree(role) 兼容（Permissions nil 回退内置 readonly 查看键）。
	roLegacy := svc.MenuList(storeauth.RoleReadonly)
	if menuKeys(roLegacy) != "user-security,sites,firewall" {
		t.Fatalf("legacy readonly menu = %s", menuKeys(roLegacy))
	}
	// 自定义角色仅 firewall.view：只看到 firewall 与自助 profile；用户分组仅 profile（无空分组）。
	custom := svc.MenuListFor("custom-1", []string{authsvc.PermFirewallView})
	if menuKeys(custom) != "user-security,firewall" {
		t.Fatalf("custom menu = %s", menuKeys(custom))
	}
	if len(custom[0].Children) != 1 || custom[0].Children[0].Key != "profile" {
		t.Fatalf("custom children = %+v", custom[0].Children)
	}
	// 自定义角色无任何权限：仅自助 profile（无权限的旧项 visibility 同时含两内置角色）。
	empty := svc.MenuListFor("custom-2", []string{})
	if menuKeys(empty) != "user-security" || len(empty[0].Children) != 1 || empty[0].Children[0].Key != "profile" {
		t.Fatalf("empty custom menu = %+v", empty)
	}
	// 权限键判定（sites.view 未授予 → 不可见）。
	other := svc.MenuListFor("custom-3", []string{authsvc.PermSiteView})
	if menuKeys(other) != "user-security,sites" {
		t.Fatalf("sites-only menu = %s", menuKeys(other))
	}
}

func menuKeys(nodes []MenuNode) string {
	out := ""
	for i, n := range nodes {
		if i > 0 {
			out += ","
		}
		out += n.Key
	}
	return out
}
