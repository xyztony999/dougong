package dbtools

import (
	"context"
	"fmt"
)

// ToolDeployed 数据库工具是否已部署（工具档案存在即已部署）——env-mgmt 面板
// 依赖包卸载警示的在用判定读契约（api-db-tools.md 进程内 OHS 提供表跨模块
// 登记：mongo-express / PHP 扩展在用 ⇔ 对应工具已部署；v0.7.1 用户裁决）。纯读
// 档案、不探测运行态，零 HTTP 接口变更。
func (s *Service) ToolDeployed(ctx context.Context, toolType string) (bool, error) {
	archives, err := s.store.Tool().List(ctx)
	if err != nil {
		return false, fmt.Errorf("dbtools: tool deployed: %w", err)
	}
	for _, a := range archives {
		if a.ToolType == toolType {
			return true, nil
		}
	}
	return false, nil
}
