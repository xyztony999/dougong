package panel

import (
	"context"
	"log/slog"
)

// 本文件是 panel-core 配置变更通知钩子提供方（api-db-tools v1.3 D-20③⑤
// 消费契约兑现，S-11-01 机制侧变更；v0.7 D-P21 扩「安全入口路径变更」）：
// config/update bindDomain 变更成功（D-P12）或 entryPathEnabled 翻转、
// regenerate-entry-path 成功后进程内同步通知已注册观察者——db-tools
// LandingService 据此刷新自动落地块与工具访问配置中烘焙的入口路径项
// （钩子主通道；启动自愈与 install/open 惰性校正为兜底）。

// ConfigChangeHook 配置变更通知钩子契约（消费方期望签名，api-db-tools
// §4.1.5）：bindDomain=""=解绑；OnEntryPathChanged 的 enabled=false 表示
// 入口路径已关闭（entryPath 为库中保留值，消费方以 enabled 为准）。调用为
// 进程内同步。调用失败（panic）不阻断配置变更——panel-core 侧 recover+slog
// （panel_config 权威已成功）；观察者侧刷新失败自行记日志，惰性校正兜底自愈。
// CLI 写命令为独立进程、进程内无观察者注册，实际不触发（消费方惰性校正与
// 启动自愈兜底，D-P21）。
type ConfigChangeHook interface {
	OnBindDomainChanged(ctx context.Context, bindDomain string)
	// OnEntryPathChanged 安全入口路径变更通知（v0.7 D-P21）：enabled=false=
	// 已关闭，entryPath=当前库中保留值。
	OnEntryPathChanged(ctx context.Context, enabled bool, entryPath string)
}

// RegisterConfigChangeHook 注册配置变更观察者（main 装配阶段调用，沿
// BootstrapAfterInstall OHS 先例；运行期只读——HTTP 服务启动前完成注册）。
func (s *Service) RegisterConfigChangeHook(h ConfigChangeHook) {
	if h != nil {
		s.configHooks = append(s.configHooks, h)
	}
}

// notifyBindDomainChanged bindDomain 变更成功后通知观察者（D-20③：钩子
// 失败不阻断配置变更——逐观察者 recover 隔离+slog）。
func (s *Service) notifyBindDomainChanged(ctx context.Context, bindDomain string) {
	for _, h := range s.configHooks {
		s.invokeConfigHook(ctx, "bindDomain", func() {
			h.OnBindDomainChanged(ctx, bindDomain)
		})
	}
}

// notifyEntryPathChanged 安全入口路径变更成功后通知观察者（v0.7 D-P21，
// 与域名联动同一决策的两面）：触发点 config/update 的 entryPathEnabled 翻转
// 与 regenerate-entry-path，均在配置事务提交之后；失败不阻断配置变更。
func (s *Service) notifyEntryPathChanged(ctx context.Context, enabled bool, entryPath string) {
	for _, h := range s.configHooks {
		s.invokeConfigHook(ctx, "entryPath", func() {
			h.OnEntryPathChanged(ctx, enabled, entryPath)
		})
	}
}

// invokeConfigHook 单观察者调用（panic 隔离——配置变更权威已成功，观察者
// 异常不得回滚/阻断；失败仅记日志，消费方惰性校正兜底）。
func (s *Service) invokeConfigHook(ctx context.Context, kind string, call func()) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "panel: config change hook panic (config change not blocked)",
				"kind", kind, "panic", r)
		}
	}()
	call()
}
