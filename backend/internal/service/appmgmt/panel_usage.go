package appmgmt

import (
	"context"
	"fmt"

	storeapp "github.com/dougong/dougong/backend/internal/store/appmgmt"
)

// HasNodeProjects 是否存在 Node 项目档案（runtime=node 的应用条目数 ≥1）——
// env-mgmt 面板依赖包卸载警示的在用判定读契约（api-app-mgmt.md §4.4/§5.1
// 跨模块登记：pm2 在用 ⇔ 存在 Node 项目；v0.7.1 用户裁决）。纯读档案，不做
// 就绪度探测、零 HTTP 接口变更。
func (s *Service) HasNodeProjects(ctx context.Context) (bool, error) {
	apps, err := s.store.App().List(ctx)
	if err != nil {
		return false, fmt.Errorf("appmgmt: has node projects: %w", err)
	}
	for i := range apps {
		if appRuntime(apps[i]) == storeapp.RuntimeNode {
			return true, nil
		}
	}
	return false, nil
}
