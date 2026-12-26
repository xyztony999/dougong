package dbmgmt

import (
	"context"
	"fmt"
	"time"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// 本文件是 database-mgmt 对 db-tools 的进程内 OHS（api-database-mgmt.md
// §4.9/§5.1 v2.4 登记 / api-db-tools.md D-10 消费契约兑现）：工具凭据取出
// 与实例就绪校验。vault 解密仅服务端（I-02：明文仅调用方内存态用毕即弃，
// 不落库不入日志不入审计）；本域不复制不持久化对方凭据。

// ToolCreds 工具凭据明文形态（db-tools D-10 契约；Host/Port 供 phpMyAdmin
// signon 建连与 mongo-express 连接串构造——socket 模式 Host=localhost/
// Port=0，mysqli localhost 语义走 socket）。
type ToolCreds struct {
	Username string
	Password string
	Host     string
	Port     int
	Engine   string
}

// ReadyInfo 实例就绪结论（§4.9 OHS 签名块权威定义，4 字段；CredentialsUpdatedAt
// 为 v2.5 additive 扩字段：= cred_updated_at，RFC3339 UTC，从未配置过为 nil——
// 消费方 db-tools 据此做「已注入版本」时间比对惰性校正，api-db-tools v1.9 D-28）。
type ReadyInfo struct {
	Ready                bool
	Reason               string
	Engine               string
	CredentialsUpdatedAt *string
}

// InstanceReadyForTool 实例就绪校验（db-tools D-10：phpmyadmin→mysql/
// mariadb；mongo_express→mongodb；redis 无对应工具）。不要求可达（凭据
// 就绪即可打开工具，引擎启停归服务管理）。
func (s *Service) InstanceReadyForTool(ctx context.Context, instanceID int64) (ReadyInfo, error) {
	_, info, err := s.readyInstanceForTool(ctx, instanceID)
	if err != nil {
		return ReadyInfo{}, err
	}
	return info, nil
}

// InstanceCredentialsForTool 凭据取出（vault 解密仅服务端；就绪前置不满足
// 返回错误——调用方 db-tools 按 DBT_006/007 语义呈现）。
func (s *Service) InstanceCredentialsForTool(ctx context.Context, instanceID int64) (ToolCreds, error) {
	inst, info, err := s.readyInstanceForTool(ctx, instanceID)
	if err != nil {
		return ToolCreds{}, err
	}
	if !info.Ready {
		return ToolCreds{}, errcode.ErrDBMCredentialsNotSet.WithData(map[string]string{"reason": info.Reason})
	}
	creds, err := decryptCreds(s.vault, inst)
	if err != nil {
		return ToolCreds{}, err
	}
	host, port := "localhost", 0
	if inst.ConnMode == storedb.ConnModeTCP {
		if inst.Host != nil {
			host = *inst.Host
		}
		if inst.Port != nil {
			port = *inst.Port
		}
	}
	return ToolCreds{
		Username: creds.Username, Password: creds.Password,
		Host: host, Port: port, Engine: inst.Engine,
	}, nil
}

// readyInstanceForTool 就绪判定内部编排（档案存在+引擎匹配+凭据已配置+
// mongo TCP 形态；v2.5：结论附带 CredentialsUpdatedAt——每次调用读 db_instance
// 现值，无进程内缓存 I-14；读取顺序由调用方保证——先取本结论再取凭据）。
func (s *Service) readyInstanceForTool(ctx context.Context, instanceID int64) (*storedb.Instance, ReadyInfo, error) {
	inst, err := s.store.Instance().GetByID(ctx, instanceID)
	if err != nil {
		return nil, ReadyInfo{}, fmt.Errorf("dbmgmt: tool ready get instance: %w", err)
	}
	if inst == nil {
		return nil, ReadyInfo{Ready: false,
			Reason: i18n.T(ctx, "实例未添加（请到数据库管理探测添加）",
				"Instance is not registered (discover and add it in Database Management)")}, nil
	}
	info := ReadyInfo{Engine: inst.Engine, CredentialsUpdatedAt: credUpdatedAtOf(inst)}
	switch {
	case storedb.IsMySQLEngine(inst.Engine):
		// phpmyadmin 目标引擎——就绪判定继续。
	case inst.Engine == storedb.EngineMongoDB:
		if inst.ConnMode != storedb.ConnModeTCP {
			info.Reason = i18n.T(ctx,
				"mongo-express 须 TCP 连接模式实例（socket 模式不支持连接串建连）",
				"mongo-express requires a TCP-mode instance (socket mode cannot build a connection string)")
			return inst, info, nil
		}
	default:
		info.Reason = i18n.T(ctx,
			"引擎无对应工具（phpmyadmin→mysql/mariadb；mongo_express→mongodb）",
			"No corresponding tool for this engine (phpmyadmin→mysql/mariadb; mongo_express→mongodb)")
		return inst, info, nil
	}
	if !inst.CredentialsSet() {
		info.Reason = i18n.T(ctx,
			"账号密码未配置（请到数据库管理配置实例账号密码）",
			"Credentials are not configured (configure the instance account in Database Management)")
		return inst, info, nil
	}
	info.Ready = true
	return inst, info, nil
}

// credUpdatedAtOf cred_updated_at → RFC3339 UTC 字符串指针（§4.9 义务③；
// 从未配置过为 nil——档位列本身为 NULL）。读取顺序约定：调用方先取本结论
// 再调 InstanceCredentialsForTool 取凭据（§4.9 义务 b，提供方不设合并读取）。
func credUpdatedAtOf(inst *storedb.Instance) *string {
	if inst.CredUpdatedAt == nil {
		return nil
	}
	s := inst.CredUpdatedAt.UTC().Format(time.RFC3339)
	return &s
}
