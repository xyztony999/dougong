package dbmgmt

import (
	"context"
	"log/slog"
	"time"
)

// crednotify.go 是登录信息变更通知契约（api-database-mgmt.md §4.9/D-29/D-30，
// v0.7 迭代 D0 报告 B7）：本模块作为登录信息权威侧，在登录信息落库事务提交
// 成功之后、HTTP 响应写出之前，按登记顺序同步调用全部订阅方；尽力而为
// （订阅方错误/panic/超时仅记运行日志，不回滚、不阻断、不重试——惰性校正
// 兜底由消费方 db-tools 承载）。签名与 api-db-tools.md D-28 契约块逐字一致。

// CredentialNotifyTimeout 单个订阅方的等待上限（D-30 ③；CREDENTIAL_NOTIFY_TIMEOUT
// 编译期常量：提供方保证订阅方不响应 ctx 时不无限阻塞写点）。
const CredentialNotifyTimeout = 30 * time.Second

// CredentialChangeSubscriber 由订阅方实现（当前为 db-tools；进程内单向依赖
// db-tools→db-mgmt 不变）。
type CredentialChangeSubscriber interface {
	// OnInstanceCredentialsChanged 在实例登录信息落库事务提交成功之后被同步调用（D-30）。
	// instanceID=db_instance.id；载荷不含登录信息——订阅方经 InstanceCredentialsForTool 自行取新值（I-14）。
	// 返回错误只被记入运行日志：不回滚、不阻断已提交的登录信息变更，提供方不重试；
	// 单个订阅方的等待上限 CREDENTIAL_NOTIFY_TIMEOUT=30s（订阅方须尊重 ctx，超时前自行回滚并返回错误）。
	// 同一实例可能被重复调用（重复提交同一登录信息、客户端重试、db-tools 惰性校正路径），实现须幂等。
	OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error
}

// CredentialChangeNotifier 由本模块 Service 实现；main 装配期由 db-tools 注册
// （dbSvc.RegisterCredentialChangeSubscriber(dbtoolsSvc)）。
type CredentialChangeNotifier interface {
	// RegisterCredentialChangeSubscriber 装配阶段调用（启动前登记完毕，运行期只读）。
	RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber)
}

// RegisterCredentialChangeSubscriber 登记订阅方（main 装配阶段调用；登记表
// 运行期只读——互斥锁仅护装配并发与测试注入）。
func (s *Service) RegisterCredentialChangeSubscriber(sub CredentialChangeSubscriber) {
	s.credMu.Lock()
	defer s.credMu.Unlock()
	s.credSubs = append(s.credSubs, sub)
}

// notifyCredentialsChanged 三写点共用编排（D-30：提交成功之后才调用、响应
// 写出之前执行完；上下文由请求上下文派生但不随浏览器断开取消——登录信息已
// 提交，通知能否完成不应取决于浏览器连接状态）。
func (s *Service) notifyCredentialsChanged(ctx context.Context, instanceID int64) {
	s.credMu.Lock()
	subs := make([]CredentialChangeSubscriber, len(s.credSubs))
	copy(subs, s.credSubs)
	s.credMu.Unlock()
	if len(subs) == 0 {
		return
	}
	nctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), CredentialNotifyTimeout)
	defer cancel()
	for _, sub := range subs {
		s.notifyOne(nctx, sub, instanceID)
	}
}

// notifyOne 单订阅方调用（错误/panic 隔离，不重试不重投；每个写点成功提交
// 后对每个订阅方恰好调用一次）。
func (s *Service) notifyOne(ctx context.Context, sub CredentialChangeSubscriber, instanceID int64) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "dbmgmt: credential change subscriber panic (isolated)",
				"instanceId", instanceID, "panic", r)
		}
	}()
	if err := sub.OnInstanceCredentialsChanged(ctx, instanceID); err != nil {
		slog.WarnContext(ctx, "dbmgmt: credential change subscriber failed (no retry, lazy correction is the fallback)",
			"instanceId", instanceID, "err", err)
	}
}

// SetDataDir 注入面板数据目录（main 装配；MongoDumpTarget/PgDumpTarget 临时
// 密码文件专用子目录落位基准，§4.10）。
func (s *Service) SetDataDir(dir string) { s.dataDir = dir }
