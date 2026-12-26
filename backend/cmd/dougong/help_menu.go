package main

import (
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// helpMenuItem 返回「帮助」菜单项登记（api-help.md v1.0 §4.6 XM-1）：
// 无 Permission（帮助模块不新增权限键，登录会话即可）；Visibility 同时
// 含 admin 与 readonly → 内置 admin / readonly 以及自定义角色登录用户均
// 可见（service/panel/menu.go menuVisible 规则）；Order 920 位于面板设置
// （900）/ 关于（910）之后；节点无子项。
func helpMenuItem() panelsvc.MenuItem {
	return panelsvc.MenuItem{
		Key:        "help",
		Title:      "帮助",
		Path:       "/help",
		Icon:       "help",
		Order:      920,
		Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly},
	}
}
