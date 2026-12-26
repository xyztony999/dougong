// credentials.go 是 mongo-express 登录信息变更传播（v0.7 B7/D-28，api-db-tools
// md v1.9；契约以提供方 api-database-mgmt.md §4.9/D-29 为权威）：
//
// 推送（主通道）：实现 database-mgmt CredentialChangeSubscriber——
// OnInstanceCredentialsChanged(ctx, instanceID)：mongo_express 已装且档案
// instance_id 匹配 → refreshMongoCredentials(trigger=hook)；失败返回错误
// （回滚后旧连接串继续生效），提供方只记日志、不阻断不重试；实现幂等
// （重复提交同一登录信息、惰性校正路径都会重复触发）。
//
// 惰性校正（兜底）：tool/list 只比对投影 credentialStale（不解密凭据、不
// 触发刷新）；access/open 比对不一致则先刷新（trigger=lazy），失败回滚 →
// DBT_012 data.reason「数据库连接信息同步失败: {原因}，工具暂不可用」。
//
// 读取顺序固定（D-28③）：先调 InstanceReadyForTool 取 CredentialsUpdatedAt、
// 再调 InstanceCredentialsForTool 取凭据——反序会在并发改密窗口把旧串标成
// 已同步；登记值即该次读到的更新时间。
//
// 刷新语义：basic auth 口令保持不变（自 cred_cipher 解密取当前口令，nginx
// 注入配置不动——basic auth 为面板自身访问控制、与数据库密码无关）；cookie/
// session 密钥重新生成（与轮换 D-08 同口径，仅使 mongo-express 自身登录态
// 失效）；成功后 cred_synced_at 与审计同事务回写（I-16/I-03）；失败回滚沿
// D-08 四步链路口径（恢复旧单元文件 + daemon-reload + 重启，旧串继续生效
// 直至下次尝试）。
package dbtools

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storedbt "github.com/dougong/dougong/backend/internal/store/dbtools"
)

// OnInstanceCredentialsChanged CredentialChangeSubscriber 实现（database-mgmt
// 契约，main 装配注册；实例登录信息落库事务提交成功后被同步调用）：mongo_
// express 已装且档案 instance_id == instanceID → 刷新单元连接串；否则返回
// nil（phpmyadmin signon 每次打开实时取 vault，无同步语义）。错误只被提供方
// 记日志（不回滚已提交的登录信息、不重试）——失败由惰性校正兜底。
func (s *Service) OnInstanceCredentialsChanged(ctx context.Context, instanceID int64) error {
	a, err := s.store.Tool().GetByType(ctx, storedbt.ToolMongoExpress)
	if err != nil {
		return fmt.Errorf("dbtools: credential change get archive: %w", err)
	}
	if a == nil || a.InstanceID == nil || *a.InstanceID != instanceID {
		return nil // 未装/非本工具目标实例——无需同步
	}
	return s.refreshMongoCredentials(ctx, nil, credTriggerHook, a)
}

// 凭据刷新触发来源（D-28⑥ 审计 detail.trigger；通知触发 source=system，
// 惰性触发 source=web、actor=打开者）。
const (
	credTriggerHook = "hook"
	credTriggerLazy = "lazy"
)

// waitForMongoReady 刷新后就绪等待（CREDENTIAL_REFRESH_READY_TIMEOUT=5s）：
// 轮询本机 127.0.0.1:8081 TCP 可连；超时不阻断（单元已 active，仅应用层
// 尚未监听）、记日志（D-28②）。
func (s *Service) waitForMongoReady(ctx context.Context, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	addr := net.JoinHostPort(MongoExpressBind, fmt.Sprintf("%d", MongoExpressPort))
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return false
		}
		conn, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(200 * time.Millisecond):
		}
	}
	return false
}

// refreshMongoCredentials 单元连接串刷新（hook 与 lazy 共用通道）：取登录
// 信息（未就绪→不刷新，记日志）→ 重渲染单元（口令不变、cookie/session 密钥
// 重新生成）→ WriteSecretFile 0600 → DaemonReload → RestartUnit → 就绪等待；
// 失败回滚旧单元（旧串继续生效直至下次尝试）；成功后 cred_synced_at 与审计
// 同事务回写（I-16）。
func (s *Service) refreshMongoCredentials(ctx context.Context, actor *authsvc.Identity, trigger string, a *storedbt.Tool) error {
	if a.InstanceID == nil {
		return fmt.Errorf("dbtools: mongo_express archive missing instance id")
	}
	// 读取顺序固定：先就绪结论（含 CredentialsUpdatedAt）、再凭据（D-28③）。
	ready, err := s.creds.InstanceReadyForTool(ctx, *a.InstanceID)
	if err != nil {
		return fmt.Errorf("dbtools: credential refresh ready check: %w", err)
	}
	if !ready.Ready {
		// 实例未配置登录信息/引擎不匹配——不刷新，记日志（D-28②；打开侧
		// 未就绪仍走 DBT_006 既有口径）。
		slog.WarnContext(ctx, "dbtools: credential refresh skipped (instance not ready)",
			"instanceId", *a.InstanceID, "reason", ready.Reason)
		return nil
	}
	creds, err := s.creds.InstanceCredentialsForTool(ctx, *a.InstanceID)
	if err != nil {
		return fmt.Errorf("dbtools: credential refresh get creds: %w", err)
	}
	// basic auth 口令保持不变（自密文解密取当前口令，nginx 注入配置不动）。
	var cj toolCredJSON
	if err := s.decryptToolCreds(a.CredCipher, &cj); err != nil {
		return err
	}
	globalRoot, err := s.deploy.NpmGlobalRoot(ctx)
	if err != nil {
		return err
	}
	cookieSecret, err := randomHex(32)
	if err != nil {
		return err
	}
	sessionSecret, err := randomHex(32)
	if err != nil {
		return err
	}
	newUnit := mongoExpressUnit(mongoUnitParams{
		AppPath: globalRoot + "/mongo-express/app.js", MongoURL: buildMongoURL(creds),
		BasicUsername: BasicAuthUsername, BasicPassword: cj.BasicAuthPassword,
		CookieSecret: cookieSecret, SessionSecret: sessionSecret,
	})
	oldUnit, err := s.deploy.ReadFile(MongoExpressUnitPath)
	if err != nil {
		return errcode.ErrDBTDeployOpFailed.WithData(map[string]any{
			"reason": i18n.T(ctx, "读取 systemd 单元文件失败: "+err.Error(),
				"Failed to read systemd unit file: "+err.Error())})
	}
	rollback := func(cause error) error {
		if rerr := s.deploy.WriteSecretFile(MongoExpressUnitPath, oldUnit); rerr != nil {
			cause = fmt.Errorf(i18n.T(ctx, "%v（回滚单元文件亦失败: %v）",
				"%v (rolling back the unit file also failed: %v)"), cause, rerr)
		}
		if rerr := s.sysd.DaemonReload(ctx); rerr != nil {
			cause = fmt.Errorf(i18n.T(ctx, "%v（回滚 daemon-reload 失败: %v）",
				"%v (rolling back daemon-reload failed: %v)"), cause, rerr)
		}
		if _, rerr := s.sysd.RestartUnit(ctx, MongoExpressUnitName); rerr != nil {
			cause = fmt.Errorf(i18n.T(ctx, "%v（回滚重启失败: %v）",
				"%v (rolling back restart failed: %v)"), cause, rerr)
		}
		return errcode.ErrDBTDeployOpFailed.WithData(map[string]any{
			"reason": i18n.T(ctx,
				"数据库连接信息同步失败: "+cause.Error()+"，工具暂不可用",
				"Failed to sync database connection info: "+cause.Error()+"; the tool is temporarily unavailable")})
	}
	if err := s.deploy.WriteSecretFile(MongoExpressUnitPath, []byte(newUnit)); err != nil {
		return rollback(err)
	}
	if err := s.sysd.DaemonReload(ctx); err != nil {
		return rollback(err)
	}
	job, err := s.sysd.RestartUnit(ctx, MongoExpressUnitName)
	if err != nil {
		return rollback(err)
	}
	if !job.Succeeded {
		return rollback(fmt.Errorf("重启服务 job result=%s", job.Reason))
	}
	// 就绪等待：超时不阻断、记日志（单元已 active，仅应用层尚未监听）。
	if !s.waitForMongoReady(ctx, CredentialRefreshReadyTimeout) {
		slog.WarnContext(ctx, "dbtools: credential refresh ready-wait timed out (unit active)",
			"instanceId", *a.InstanceID)
	}
	// 成功：cred_synced_at 与审计同事务回写（I-16/I-03）。
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return rollback(fmt.Errorf("dbtools: credential refresh tx: %w", err))
	}
	defer func() { _ = tx.Rollback() }()
	syncedAt := ""
	if ready.CredentialsUpdatedAt != nil {
		syncedAt = *ready.CredentialsUpdatedAt
	}
	if err := tx.Tool().UpdateCredSyncedAt(ctx, a.ToolType, syncedAt); err != nil {
		return rollback(err)
	}
	source := audit.SourceSystem
	actorName := "system"
	entry := audit.Entry{
		Category: audit.CategoryChange, Action: AuditActionCredentialRefreshed,
		ObjectType: ObjectTypeTool, ObjectID: a.ToolType,
		Detail: map[string]any{
			"toolType": a.ToolType, "instanceId": *a.InstanceID, "trigger": trigger,
		},
		Result: audit.ResultSuccess, Source: source, ActorName: actorName,
	}
	if trigger == credTriggerLazy && actor != nil {
		entry.Source = audit.SourceWeb
		entry.ActorName = actor.Username
		id := actor.UserID
		entry.ActorID = &id
	}
	if err := tx.Audit().Append(ctx, entry, s.clock()); err != nil {
		return rollback(err)
	}
	if err := tx.Commit(); err != nil {
		return rollback(err)
	}
	return nil
}

// syncMongoCredentialsLazy open 惰性校正（D-28③）：比对档案 cred_synced_at
// 与当前 CredentialsUpdatedAt——不一致（含档案 NULL 旧档案/实例未配置登录
// 信息）则先刷新（trigger=lazy）；一致零动作。比对不解密凭据。刷新失败
// （回滚后）→ 返回 DBT_012（open 侧呈现 reason）；未就绪→不刷新记日志
// （打开侧既有口径不受影响）。
func (s *Service) syncMongoCredentialsLazy(ctx context.Context, actor *authsvc.Identity, a *storedbt.Tool) error {
	if a.InstanceID == nil {
		return nil
	}
	ready, err := s.creds.InstanceReadyForTool(ctx, *a.InstanceID)
	if err != nil {
		// 就绪结论读取失败（存储层故障）：如实拦截——不虚构可打开。
		return fmt.Errorf("dbtools: credential lazy ready check: %w", err)
	}
	if !credentialSynced(a.CredSyncedAt, ready.CredentialsUpdatedAt) {
		return s.refreshMongoCredentials(ctx, actor, credTriggerLazy, a)
	}
	return nil
}

// credentialSynced 比对口径（D-28③⑦）：档案时间戳与当前 CredentialsUpdatedAt
// 字符串逐一相等=已同步；档案 NULL（旧档案）、当前 null（实例未配置登录信息）、
// 不等均计「待同步」。
func credentialSynced(syncedAt, updatedAt *string) bool {
	if syncedAt == nil || updatedAt == nil {
		return false
	}
	return *syncedAt == *updatedAt
}

// credentialStalePtr tool/list credentialStale 投影（D-28③，只读比对：不解密
// 凭据、不触发刷新）：未装=null；phpmyadmin 恒 null（signon 实时取 vault 无
// 同步语义）；mongo_express=档案 cred_synced_at ≠ 当前 CredentialsUpdatedAt
// 计 true（档案 NULL 旧档案、实例未配置登录信息〔当前值 null〕均 true）；
// 就绪结论读取失败=null（探测失败不虚构，D-02）。
func (s *Service) credentialStalePtr(ctx context.Context, a *storedbt.Tool) *bool {
	if a == nil || a.ToolType != storedbt.ToolMongoExpress || a.InstanceID == nil {
		return nil
	}
	ready, err := s.creds.InstanceReadyForTool(ctx, *a.InstanceID)
	if err != nil {
		return nil
	}
	stale := !credentialSynced(a.CredSyncedAt, ready.CredentialsUpdatedAt)
	return &stale
}
