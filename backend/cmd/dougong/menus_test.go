package main

import (
	"testing"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// menus_test.go 覆盖 file-manager 菜单登记（含 v0.8.1 B3 磁盘配额入口
// /files/quota）：admin 与 readonly 均下发，无 file.view 权限的自定义角色不下发。

func findMenuNode(nodes []panelsvc.MenuNode, key string) *panelsvc.MenuNode {
	for i := range nodes {
		if nodes[i].Key == key {
			return &nodes[i]
		}
	}
	return nil
}

func TestRegisterFileMenusIncludesQuota(t *testing.T) {
	reg := panelsvc.NewMenuRegistry()
	registerFileMenus(reg)

	want := map[string]struct {
		path, title, icon string
		order             int
	}{
		"files":       {"/files", "文件管理", "files", 300},
		"files-trash": {"/files/trash", "回收站", "trash", 310},
		"files-quota": {"/files/quota", "磁盘配额", "quota", 320},
	}
	checkAll := func(label, role string, perms []string) []panelsvc.MenuNode {
		t.Helper()
		nodes := reg.TreeFor(role, perms)
		for key, w := range want {
			node := findMenuNode(nodes, key)
			if node == nil {
				t.Fatalf("%s menu missing %s: %+v", label, key, nodes)
			}
			if node.Path != w.path || node.Title != w.title || node.Icon != w.icon || node.Order != w.order {
				t.Fatalf("%s menu %s = %+v, want path=%s title=%s icon=%s order=%d",
					label, key, *node, w.path, w.title, w.icon, w.order)
			}
		}
		return nodes
	}

	// admin：全量下发。
	checkAll("admin", storeauth.RoleAdmin, authsvc.AllPermissionCodes())
	// readonly：持 file.view（15 查看键之一）→ 三个文件菜单均下发。
	checkAll("readonly", storeauth.RoleReadonly, authsvc.ReadonlyPermissions())
	// 兼容口径 Tree(role)（Permissions 为 nil 回退内置 readonly 查看键）同样下发。
	if findMenuNode(reg.Tree(storeauth.RoleReadonly), "files-quota") == nil {
		t.Fatal("legacy readonly Tree missing files-quota")
	}
	// 自定义角色持 file.view：可见。
	if findMenuNode(reg.TreeFor("custom-file", []string{authsvc.PermFileView}), "files-quota") == nil {
		t.Fatal("custom role with file.view missing files-quota")
	}
	// 无 file.view 权限的自定义角色：不下发。
	for _, tc := range []struct {
		name  string
		perms []string
	}{
		{"site-only", []string{authsvc.PermSiteView}},
		{"empty", []string{}},
	} {
		nodes := reg.TreeFor("custom-"+tc.name, tc.perms)
		if findMenuNode(nodes, "files-quota") != nil {
			t.Fatalf("custom role %s without file.view got files-quota: %+v", tc.name, nodes)
		}
	}
}
