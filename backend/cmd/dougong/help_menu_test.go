package main

import (
	"testing"

	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// TestHelpMenuItemRegistration 锁定 api-help.md v1.0 §4.6 XM-1 的菜单登记：
// 菜单项字段、无 Permission、两角色 + 自定义角色登录用户可见、无子项。
func TestHelpMenuItemRegistration(t *testing.T) {
	item := helpMenuItem()
	if item.Key != "help" || item.Title != "帮助" || item.Path != "/help" || item.Icon != "help" || item.Order != 920 {
		t.Fatalf("help menu item = %+v", item)
	}
	if item.Permission != "" {
		t.Fatalf("help menu must not require permission, got %q", item.Permission)
	}
	if len(item.Visibility) != 2 || item.Visibility[0] != storeauth.RoleAdmin || item.Visibility[1] != storeauth.RoleReadonly {
		t.Fatalf("help menu visibility = %v", item.Visibility)
	}

	reg := panelsvc.NewMenuRegistry()
	reg.Register(helpMenuItem())

	findHelp := func(nodes []panelsvc.MenuNode) *panelsvc.MenuNode {
		for i := range nodes {
			if nodes[i].Key == "help" {
				return &nodes[i]
			}
		}
		return nil
	}

	tests := []struct {
		name  string
		role  string
		perms []string
	}{
		{"admin", storeauth.RoleAdmin, nil},
		{"readonly", storeauth.RoleReadonly, nil},
		{"custom role empty permissions", "custom-7", []string{}},
		{"custom role with other permissions", "custom-8", []string{"firewall.view"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes := reg.TreeFor(tt.role, tt.perms)
			node := findHelp(nodes)
			if node == nil {
				t.Fatalf("role=%s menu=%+v, want help visible", tt.role, nodes)
			}
			if node.Path != "/help" || node.Icon != "help" || node.Order != 920 {
				t.Fatalf("help node = %+v", *node)
			}
			if len(node.Children) != 0 {
				t.Fatalf("help node children = %+v, want none", node.Children)
			}
		})
	}
}
