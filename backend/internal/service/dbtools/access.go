package dbtools

import (
	"context"
	"encoding/base64"
	"fmt"
	"path/filepath"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storedbt "github.com/dougong/dougong/backend/internal/store/dbtools"
)

// ---- 工具访问（D-09/D-08；admin 专属 ⚠️A10 由 api 层 RoleRequired 承载）----

// requireInstalledRunning 已装+运行态就绪前置（open/reopen 共用；运行态
// false/null→DBT_012 服务未运行，不虚构可打开）。
func (s *Service) requireInstalledRunning(ctx context.Context, toolType string) (*storedbt.Tool, error) {
	a, err := s.store.Tool().GetByType(ctx, toolType)
	if err != nil {
		return nil, fmt.Errorf("dbtools: get archive: %w", err)
	}
	if a == nil {
		return nil, errcode.ErrDBTNotInstalled.WithData(map[string]any{"installed": false})
	}
	if r := s.probeRunning(ctx, toolType, a); r == nil || !*r {
		return nil, errcode.ErrDBTDeployOpFailed.WithData(map[string]any{"reason": i18n.T(ctx, "工具服务未运行", "Tool service is not running")})
	}
	return a, nil
}

// Open POST /dbtool/access/open：phpmyadmin 签发 signon 令牌（实例绑定）+
// 工具 URL 附令牌片段；mongo_express gating+basic auth 服务端注入直达。
// 令牌明文仅此次响应下发 admin 浏览器；凭据永不下发（I-02）。
//
// v0.7 前置惰性同步（D-27/D-28）：①staleCheck→不一致项 rebakeEntryPath
// （含旧装机回环地址迁到规范路径；失败不阻断打开、记日志）；②mongo_express
// 另比对档案 cred_synced_at 与 InstanceReadyForTool 返回的 CredentialsUpdatedAt
// →不一致则 refreshMongoCredentials（失败回滚→DBT_012，data.reason「数据库
// 连接信息同步失败: {原因}，工具暂不可用」；成功后同事务更新 cred_synced_at
// 与审计 dbt_credential_refreshed〔trigger=lazy〕）。
func (s *Service) Open(ctx context.Context, actor *authsvc.Identity, toolType string,
	instanceID *int64, requestHost string) (*OpenData, error) {
	if CatalogByType(toolType) == nil {
		return nil, errcode.ErrDBTInvalidToolType
	}
	a, err := s.requireInstalledRunning(ctx, toolType)
	if err != nil {
		return nil, err
	}
	pa, err := s.panel.PanelAccess(ctx)
	if err != nil {
		return nil, fmt.Errorf("dbtools: panel access: %w", err)
	}
	ref, err := parseSiteRef(a.SiteRef)
	if err != nil {
		return nil, err
	}
	// v0.7 D-27：访问配置惰性同步（入口路径烘焙项；失败不阻断打开）。
	s.syncEntryPathForRef(ctx, toolType, ref, pa)
	// v0.7 D-28：mongo_express 登录信息惰性同步（比对→刷新；失败回滚后
	// DBT_012——不虚构可连接）。
	if toolType == storedbt.ToolMongoExpress {
		if err := s.syncMongoCredentialsLazy(ctx, actor, a); err != nil {
			return nil, err
		}
	}
	// v1.3 惰性校正（D-20④）：自动块 server_name 与当前 BindDomain 比对，
	// 不一致刷新（自愈钩子失败/重启窗口）；失败不阻断打开（slog 降级）。
	// v1.4（D-24）：返回值=落盘实况 TLS 监听判定——URL 分支与 nginx 实际
	// 监听一致（刷新失败窗口沿磁盘旧态，不虚设 https）。
	tlsPort := s.lazyRefreshLanding(ctx, ref, pa)
	base, dynamic := s.toolBaseHost(ref, pa, requestHost, tlsPort)
	if dynamic {
		return nil, errcode.ErrDBTDeployOpFailed.WithData(map[string]any{
			"reason": i18n.T(ctx,
				"无法确定工具访问域名（站点配置无具体 server_name 且未绑定域名）",
				"Cannot determine the tool access domain (site config has no concrete server_name and no domain is bound)")})
	}
	data := &OpenData{ToolType: toolType}
	detail := map[string]any{"toolType": toolType}
	if toolType == storedbt.ToolPHPMyAdmin {
		if instanceID == nil {
			return nil, errcode.ErrValidation.WithFields(errcode.Field(
				"instanceId", "phpmyadmin 打开须指定目标实例",
				"phpmyadmin open requires a target instance"))
		}
		if err := s.checkInstanceReady(ctx, *instanceID); err != nil {
			return nil, err
		}
		token, exp, ierr := s.signon.Issue(ctx, actorSessionDigest(actor), *instanceID)
		if ierr != nil {
			return nil, ierr
		}
		data.URL = base + ToolPathPrefixPHPMyAdmin + "?dg_signon=" + token
		expStr := formatTS(exp)
		data.TokenExpiresAt = &expStr
		detail["instanceId"] = *instanceID
	} else {
		data.URL = base + ToolPathPrefixMongoExpress
	}
	// 访问开启审计（D-16：detail 不含令牌/凭据明文）。
	s.recordAudit(ctx, actor, AuditActionToolAccessed, ObjectTypeTool, toolType, detail)
	return data, nil
}

// Reopen GET /dbtool/access/reopen（v1.2 W3：phpMyAdmin SignonURL 重认证
// GET 落地载体）：admin 会话 gating（api 层）+ 实例就绪 + 重签新令牌 →
// 返回工具 URL（handler 302）。与 open 同一令牌规约，不放宽任何校验。
func (s *Service) Reopen(ctx context.Context, actor *authsvc.Identity, instanceID int64, requestHost string) (string, error) {
	a, err := s.requireInstalledRunning(ctx, storedbt.ToolPHPMyAdmin)
	if err != nil {
		return "", err
	}
	if err := s.checkInstanceReady(ctx, instanceID); err != nil {
		return "", err
	}
	pa, err := s.panel.PanelAccess(ctx)
	if err != nil {
		return "", fmt.Errorf("dbtools: panel access: %w", err)
	}
	ref, err := parseSiteRef(a.SiteRef)
	if err != nil {
		return "", err
	}
	// v0.7 D-27：访问配置惰性同步（SignonURL 前缀跟随当前入口路径，及回环
	// 规范路径迁移；失败不阻断）。
	s.syncEntryPathForRef(ctx, storedbt.ToolPHPMyAdmin, ref, pa)
	// v1.3 惰性校正（D-20④，同 access/open 口径）；v1.4 TLS 判定同口径（D-24）。
	tlsPort := s.lazyRefreshLanding(ctx, ref, pa)
	base, dynamic := s.toolBaseHost(ref, pa, requestHost, tlsPort)
	if dynamic {
		return "", errcode.ErrDBTDeployOpFailed.WithData(map[string]any{
			"reason": i18n.T(ctx, "无法确定工具访问域名", "Cannot determine the tool access domain")})
	}
	token, _, ierr := s.signon.Issue(ctx, actorSessionDigest(actor), instanceID)
	if ierr != nil {
		return "", ierr
	}
	s.recordAudit(ctx, actor, AuditActionToolAccessed, ObjectTypeTool, storedbt.ToolPHPMyAdmin,
		map[string]any{"toolType": storedbt.ToolPHPMyAdmin, "instanceId": instanceID, "reopen": true})
	return base + ToolPathPrefixPHPMyAdmin + "?dg_signon=" + token, nil
}

// Rotate POST /dbtool/access/rotate（D-08 四步链路 I-C02：生成新口令→
// 秘密文件+systemd env 更新→重启服务→成功后密文替换+审计同事务；失败
// 回滚文件旧口令保持有效）。仅 mongo_express（phpmyadmin→DBT_009）。
func (s *Service) Rotate(ctx context.Context, actor *authsvc.Identity, toolType string) (*RotateData, error) {
	if CatalogByType(toolType) == nil {
		return nil, errcode.ErrDBTInvalidToolType
	}
	if toolType != storedbt.ToolMongoExpress {
		return nil, errcode.ErrDBTRotateNotSupported
	}
	a, err := s.store.Tool().GetByType(ctx, toolType)
	if err != nil {
		return nil, fmt.Errorf("dbtools: rotate get archive: %w", err)
	}
	if a == nil {
		return nil, errcode.ErrDBTNotInstalled.WithData(map[string]any{"installed": false})
	}
	if a.InstanceID == nil {
		return nil, errcode.ErrDBTDeployOpFailed.WithData(map[string]any{"reason": i18n.T(ctx, "档案缺少目标实例引用", "Archive is missing the target instance reference")})
	}
	var oldCreds toolCredJSON
	if err := s.decryptToolCreds(a.CredCipher, &oldCreds); err != nil {
		return nil, err
	}
	// v0.7 D-28：读取顺序固定——先就绪结论（CredentialsUpdatedAt）再凭据；
	// 轮换以当前登录信息重渲染单元，成功后同事务回写 cred_synced_at。
	ready, err := s.creds.InstanceReadyForTool(ctx, *a.InstanceID)
	if err != nil {
		return nil, fmt.Errorf("dbtools: rotate ready check: %w", err)
	}
	creds, err := s.creds.InstanceCredentialsForTool(ctx, *a.InstanceID)
	if err != nil {
		return nil, err
	}
	authConfPath := filepath.Join(s.toolDir, MongoExpressAuthConfName)
	oldAuthConf, err := s.deploy.ReadFile(authConfPath)
	if err != nil {
		return nil, errcode.ErrDBTDeployOpFailed.WithData(map[string]any{
			"reason": i18n.T(ctx, "读取 basic auth 秘密文件失败: "+err.Error(),
				"Failed to read basic auth secret file: "+err.Error())})
	}
	oldUnit, err := s.deploy.ReadFile(MongoExpressUnitPath)
	if err != nil {
		return nil, errcode.ErrDBTDeployOpFailed.WithData(map[string]any{
			"reason": i18n.T(ctx, "读取 systemd 单元文件失败: "+err.Error(),
				"Failed to read systemd unit file: "+err.Error())})
	}
	globalRoot, err := s.deploy.NpmGlobalRoot(ctx)
	if err != nil {
		return nil, err
	}
	passRaw, err := randomBytes(BasicAuthPasswordBytes)
	if err != nil {
		return nil, err
	}
	newPassword := base64.RawURLEncoding.EncodeToString(passRaw)
	cookieSecret, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	sessionSecret, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	newUnit := mongoExpressUnit(mongoUnitParams{
		AppPath: globalRoot + "/mongo-express/app.js", MongoURL: buildMongoURL(creds),
		BasicUsername: BasicAuthUsername, BasicPassword: newPassword,
		CookieSecret: cookieSecret, SessionSecret: sessionSecret,
	})
	// 四步链路：秘密文件+单元更新 → daemon-reload → 重启；失败回滚。
	rollback := func(cause error) error {
		if rerr := s.deploy.WriteSecretFile(authConfPath, oldAuthConf); rerr != nil {
			cause = fmt.Errorf(i18n.T(ctx, "%v（回滚 auth.conf 亦失败: %v）",
				"%v (rolling back auth.conf also failed: %v)"), cause, rerr)
		}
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
		return errcode.ErrDBTDeployOpFailed.WithData(map[string]any{"reason": cause.Error()})
	}
	if err := s.deploy.WriteSecretFile(authConfPath, []byte(mongoExpressAuthConf(newPassword))); err != nil {
		return nil, rollback(err)
	}
	if err := s.deploy.WriteSecretFile(MongoExpressUnitPath, []byte(newUnit)); err != nil {
		return nil, rollback(err)
	}
	if err := s.sysd.DaemonReload(ctx); err != nil {
		return nil, rollback(err)
	}
	job, err := s.sysd.RestartUnit(ctx, MongoExpressUnitName)
	if err != nil {
		return nil, rollback(err)
	}
	if !job.Succeeded {
		return nil, rollback(fmt.Errorf("重启服务 job result=%s", job.Reason))
	}
	// 成功后密文替换+cred_synced_at 回写+审计同事务（I-C02/I-03/I-16；detail
	// 不含口令）。
	newCipher, err := s.vault.Encrypt(marshalToolCreds(toolCredJSON{BasicAuthPassword: newPassword}))
	if err != nil {
		return nil, rollback(err)
	}
	tx, err := s.store.BeginTx(ctx)
	if err != nil {
		return nil, rollback(fmt.Errorf("dbtools: rotate tx: %w", err))
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.Tool().UpdateCredCipher(ctx, toolType, newCipher); err != nil {
		return nil, rollback(err)
	}
	syncedAt := ""
	if ready.CredentialsUpdatedAt != nil {
		syncedAt = *ready.CredentialsUpdatedAt
	}
	if err := tx.Tool().UpdateCredSyncedAt(ctx, toolType, syncedAt); err != nil {
		return nil, rollback(err)
	}
	if err := tx.Audit().Append(ctx, auditEntry(actor, AuditActionCredentialRotated,
		ObjectTypeTool, toolType, map[string]any{"toolType": toolType}), s.clock()); err != nil {
		return nil, rollback(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, rollback(err)
	}
	return &RotateData{ToolType: toolType, RotatedAt: formatTS(s.clock())}, nil
}

func actorSessionDigest(actor *authsvc.Identity) string {
	if actor == nil {
		return ""
	}
	return actor.SessionDigest
}
