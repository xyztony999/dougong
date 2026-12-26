package main

import (
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// registerFileMenus 登记 file-manager 菜单项（构建期装配；抽为函数便于对真实
// MenuRegistry 做权限过滤测试）。菜单对齐 PageSpec 第 7 节路由（/files、
// /files/trash、/files/quota 两角色可见——entry/list、trash/list 与配额只读
// 三接口全可看 ADR-018；edit 页为 /files 内导航非菜单项）。
func registerFileMenus(reg *panelsvc.MenuRegistry) {
	reg.Register(
		panelsvc.MenuItem{Key: "files", Permission: "file.view", Title: "文件管理", Path: "/files",
			Icon: "files", Order: 300, Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
		panelsvc.MenuItem{Key: "files-trash", Permission: "file.view", Title: "回收站", Path: "/files/trash",
			Icon: "trash", Order: 310, Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
		panelsvc.MenuItem{Key: "files-quota", Permission: "file.view", Title: "磁盘配额", Path: "/files/quota",
			Icon: "quota", Order: 320, Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
	)
}
