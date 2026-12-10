package envmgmt

import "context"

// PanelUsageAdapters PanelUsageGateway 的 main 装配适配器（api-env-mgmt.md
// v1.9 D-30 用户裁决增补）：app-mgmt Service 提供 HasNodeProjects、db-tools
// Service 提供 ToolDeployed，各自满足一个窄接口——消费方（本包）定义契约、
// main 装配注入，Go 包依赖方向不变（env-mgmt 不 import appmgmt/dbtools）。
type PanelUsageAdapters struct {
	Apps interface {
		HasNodeProjects(ctx context.Context) (bool, error)
	}
	Tools interface {
		ToolDeployed(ctx context.Context, toolType string) (bool, error)
	}
}

// HasNodeProjects 应用管理里是否存在 Node 项目（pm2 在用判定）。
func (a PanelUsageAdapters) HasNodeProjects(ctx context.Context) (bool, error) {
	return a.Apps.HasNodeProjects(ctx)
}

// ToolDeployed 数据库工具是否已部署（mongo-express / PHP 扩展在用判定）。
func (a PanelUsageAdapters) ToolDeployed(ctx context.Context, toolType string) (bool, error) {
	return a.Tools.ToolDeployed(ctx, toolType)
}

// 编译期断言：适配器实现 PanelUsageGateway 契约。
var _ PanelUsageGateway = PanelUsageAdapters{}
