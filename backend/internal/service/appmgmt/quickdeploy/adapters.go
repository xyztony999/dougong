package quickdeploy

import (
	"context"
	"errors"
	"io"
	"strconv"

	"github.com/dougong/dougong/backend/internal/i18n"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	dbmgmtsvc "github.com/dougong/dougong/backend/internal/service/dbmgmt"
	sitesvc "github.com/dougong/dougong/backend/internal/service/sitemgmt"
)

// DatabaseInstance 是已校验可用的 MySQL/MariaDB 实例（端口供容器内连接）。
type DatabaseInstance struct {
	ID     int64
	Port   int
	Engine string
}

// DatabaseProvisioner 是 database-mgmt 进程内 OHS 消费契约（adapter 在
// app-mgmt；提供方为 dbmgmt 既有公开方法——api-database-mgmt.md v2.9）。
type DatabaseProvisioner interface {
	ValidateInstance(ctx context.Context, instanceID int64) (DatabaseInstance, error)
	CreateDatabase(ctx context.Context, actor *authsvc.Identity, instanceID int64, name, charset string) error
	CreateDBUser(ctx context.Context, actor *authsvc.Identity, instanceID int64, username, host, password string) error
	GrantDBUser(ctx context.Context, actor *authsvc.Identity, instanceID int64, username, host, database, level string) error
	DeleteDBUser(ctx context.Context, actor *authsvc.Identity, instanceID int64, username, host string) error
	DeleteDatabase(ctx context.Context, actor *authsvc.Identity, instanceID int64, name string) error
}

type dbProvisionerAdapter struct{ svc *dbmgmtsvc.Service }

// AdaptDatabaseProvisioner 将 *dbmgmtsvc.Service 适配为 quickdeploy 的数据库
// 配套通道（main 装配注入；编译期断言满足接口）。
func AdaptDatabaseProvisioner(svc *dbmgmtsvc.Service) DatabaseProvisioner {
	return &dbProvisionerAdapter{svc: svc}
}

func (a *dbProvisionerAdapter) ValidateInstance(ctx context.Context, instanceID int64) (DatabaseInstance, error) {
	if a == nil || a.svc == nil {
		return DatabaseInstance{}, errors.New(i18n.T(ctx,
			"数据库管理模块不可用", "Database management is unavailable"))
	}
	list, err := a.svc.ListInstances(ctx, "")
	if err != nil {
		return DatabaseInstance{}, err
	}
	var item *dbmgmtsvc.InstanceItem
	for i := range list.Items {
		if list.Items[i].ID == instanceID {
			item = &list.Items[i]
			break
		}
	}
	if item == nil {
		return DatabaseInstance{}, errors.New(i18n.T(ctx,
			"实例不存在", "Instance not found"))
	}
	if item.Engine != "mysql" && item.Engine != "mariadb" {
		return DatabaseInstance{}, errors.New(i18n.T(ctx,
			"只支持 MySQL 或 MariaDB 实例", "Only MySQL or MariaDB instances are supported"))
	}
	if item.ConnMode != "tcp" {
		return DatabaseInstance{}, errors.New(i18n.T(ctx,
			"实例须为 TCP 连接模式", "The instance must use TCP connection mode"))
	}
	if item.ConnState != "reachable" {
		return DatabaseInstance{}, errors.New(i18n.T(ctx,
			"实例连接不可达", "The instance is unreachable"))
	}
	if !item.CredentialsSet {
		return DatabaseInstance{}, errors.New(i18n.T(ctx,
			"实例未配置登录信息", "No credentials are configured for the instance"))
	}
	if item.Port == nil || *item.Port <= 0 {
		return DatabaseInstance{}, errors.New(i18n.T(ctx,
			"实例未配置端口", "The instance has no port configured"))
	}
	return DatabaseInstance{ID: item.ID, Port: *item.Port, Engine: item.Engine}, nil
}

func (a *dbProvisionerAdapter) CreateDatabase(ctx context.Context, actor *authsvc.Identity,
	instanceID int64, name, charset string) error {
	_, err := a.svc.CreateDatabase(ctx, actor, dbmgmtsvc.DatabaseCreateRequest{
		InstanceID: instanceID, Name: name, Charset: charset,
	})
	return err
}

func (a *dbProvisionerAdapter) CreateDBUser(ctx context.Context, actor *authsvc.Identity,
	instanceID int64, username, host, password string) error {
	_, err := a.svc.CreateDBUser(ctx, actor, dbmgmtsvc.DBUserCreateRequest{
		InstanceID: instanceID, Username: username, Host: host, Password: password,
	})
	return err
}

func (a *dbProvisionerAdapter) GrantDBUser(ctx context.Context, actor *authsvc.Identity,
	instanceID int64, username, host, database, level string) error {
	_, err := a.svc.GrantDBUser(ctx, actor, dbmgmtsvc.DBUserGrantRequest{
		InstanceID: instanceID, Username: username, Host: host,
		Database: database, Level: level,
	})
	return err
}

func (a *dbProvisionerAdapter) DeleteDBUser(ctx context.Context, actor *authsvc.Identity,
	instanceID int64, username, host string) error {
	_, err := a.svc.DeleteDBUser(ctx, actor, dbmgmtsvc.DBUserRevokeRequest{
		InstanceID: instanceID, Username: username, Host: host,
	})
	return err
}

func (a *dbProvisionerAdapter) DeleteDatabase(ctx context.Context, actor *authsvc.Identity,
	instanceID int64, name string) error {
	_, err := a.svc.DeleteDatabase(ctx, actor, dbmgmtsvc.DatabaseDeleteRequest{
		InstanceID: instanceID, Name: name,
	})
	return err
}

// DumpStream database-mgmt 公开 OHS（v1.8 D-27/D-30；应用备份 database.sql
// 来源——凭据值不进入本域，流由调用方 Close）。
func (a *dbProvisionerAdapter) DumpStream(ctx context.Context, instanceID int64, database string) (io.ReadCloser, error) {
	if a == nil || a.svc == nil {
		return nil, errors.New(i18n.T(ctx,
			"数据库管理模块不可用", "Database management is unavailable"))
	}
	return a.svc.DumpStream(ctx, instanceID, database)
}

// SiteCreateParams 是自动建反代站参数。
type SiteCreateParams struct {
	Domain   string
	HostPort int
}

// SiteUpdateParams 是 HTTPS 复用证书时更新站点监听参数。
type SiteUpdateParams struct {
	SiteID string
	Domain string
	Listen []string
}

// CertInfo 是证书清单投影（HTTPS 复用判定所需字段）。
type CertInfo struct {
	ID            int64
	PrimaryDomain string
	Domains       []string
	Status        string
}

// AutoSiteGateway 是 site-mgmt 进程内 OHS 消费契约（adapter 在 app-mgmt；
// 提供方为 sitemgmt 既有公开方法——api-site-mgmt.md v3.4）。
type AutoSiteGateway interface {
	CreateReverseProxySite(ctx context.Context, actor *authsvc.Identity, p SiteCreateParams) (siteID string, err error)
	CertList(ctx context.Context) ([]CertInfo, error)
	UpdateSite(ctx context.Context, actor *authsvc.Identity, p SiteUpdateParams) error
	CertDeploy(ctx context.Context, actor *authsvc.Identity, certID int64, siteID string) error
	DeleteSite(ctx context.Context, actor *authsvc.Identity, siteID string) error
}

type siteAdapter struct{ svc *sitesvc.Service }

// AdaptAutoSite 将 *sitesvc.Service 适配为 quickdeploy 的自动建站通道。
func AdaptAutoSite(svc *sitesvc.Service) AutoSiteGateway { return &siteAdapter{svc: svc} }

func (a *siteAdapter) CreateReverseProxySite(ctx context.Context, actor *authsvc.Identity,
	p SiteCreateParams) (string, error) {
	ws := true
	data, err := a.svc.CreateSite(ctx, actor, sitesvc.CreateSiteRequest{
		Type:        sitesvc.SiteTypeReverseProx,
		ServerNames: []string{p.Domain},
		Listen:      "80",
		// site-mgmt 上游形态校验要求 http(s)://host[:port]（SITE_008）。
		Upstream:  "http://127.0.0.1:" + strconv.Itoa(p.HostPort),
		Websocket: &ws,
	})
	if err != nil {
		return "", err
	}
	return data.SiteID, nil
}

// UpdateReverseProxySiteUpstream 反代上游端口联动（应用 hostPort 修改后同步
// 自动建站的上游地址；site-mgmt UpdateProxy 既有服务方法）。
func (a *siteAdapter) UpdateReverseProxySiteUpstream(ctx context.Context, actor *authsvc.Identity,
	siteID string, hostPort int) error {
	ws := true
	_, err := a.svc.UpdateProxy(ctx, actor, sitesvc.UpdateProxyRequest{
		SiteID:    siteID,
		Upstream:  "http://127.0.0.1:" + strconv.Itoa(hostPort),
		Websocket: &ws,
	})
	return err
}

func (a *siteAdapter) CertList(ctx context.Context) ([]CertInfo, error) {
	data, err := a.svc.CertList(ctx, "", "")
	if err != nil {
		return nil, err
	}
	out := make([]CertInfo, 0, len(data.Items))
	for _, it := range data.Items {
		out = append(out, CertInfo{
			ID:            it.ID,
			PrimaryDomain: it.PrimaryDomain,
			Domains:       it.Domains,
			Status:        it.Status,
		})
	}
	return out, nil
}

func (a *siteAdapter) UpdateSite(ctx context.Context, actor *authsvc.Identity, p SiteUpdateParams) error {
	_, err := a.svc.UpdateSite(ctx, actor, sitesvc.UpdateSiteRequest{
		SiteID:      p.SiteID,
		ServerNames: []string{p.Domain},
		Listen:      p.Listen,
	})
	return err
}

func (a *siteAdapter) CertDeploy(ctx context.Context, actor *authsvc.Identity, certID int64, siteID string) error {
	_, err := a.svc.CertDeploy(ctx, actor, sitesvc.CertRefRequest{CertID: certID, SiteID: siteID})
	return err
}

func (a *siteAdapter) DeleteSite(ctx context.Context, actor *authsvc.Identity, siteID string) error {
	_, err := a.svc.DeleteSite(ctx, actor, sitesvc.SiteDeleteRequest{SiteID: siteID})
	return err
}

// 编译期断言：适配器满足消费契约。
var (
	_ DatabaseProvisioner     = (*dbProvisionerAdapter)(nil)
	_ dumpStreamer            = (*dbProvisionerAdapter)(nil)
	_ AutoSiteGateway         = (*siteAdapter)(nil)
	_ siteUpstreamSyncGateway = (*siteAdapter)(nil)
)
