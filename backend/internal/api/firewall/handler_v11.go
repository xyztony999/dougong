package firewall

import (
	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	fwsvc "github.com/dougong/dougong/backend/internal/service/firewall"
	"github.com/gin-gonic/gin"
)

// handler_v11.go 是 v1.1 新增 9 接口（§4.2~§4.4：服务规则 ×3、名单 ×3、区域
// ×3）的传输层薄壳（绑定 → service → 包络响应；值域校验唯一权威在 service
// 层——R-14）。来源地址取数口径=panel-core D-P25：ClientIP=c.ClientIP()、
// PeerIP=c.RemoteIP()，归因判定在 service（D-16 / Gate 1 W-02 裁定）。

// serviceRuleCreateRequest 是 service-rule/create 请求体（§4.2.4：{service,
// source?, action, confirmDanger?}）。
type serviceRuleCreateRequest struct {
	Service       string  `json:"service"`
	Source        *string `json:"source"`
	Action        string  `json:"action"`
	ConfirmDanger bool    `json:"confirmDanger"`
}

// addressRuleCreateRequest 是 address-rule/create 请求体（§4.3.4：{address,
// action, confirmDanger?}——无端口参数，I-14）。
type addressRuleCreateRequest struct {
	Address       string `json:"address"`
	Action        string `json:"action"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// zoneSetDefaultRequest 是 zone/set-default 请求体（§4.4.4：{zone,
// confirmDanger?}）。
type zoneSetDefaultRequest struct {
	Zone          string `json:"zone"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// zoneBindRequest 是 zone/bind-interface 请求体（§4.4.4：{zone, interface,
// confirmDanger?}）。
type zoneBindRequest struct {
	Zone          string `json:"zone"`
	Interface     string `json:"interface"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

// clientSource 组装当前请求者来源地址（D-P25 同源取数；可信代理规则由
// server.SetTrustedProxies 与 service.trustedProxies 同值生效）。
func clientSource(c *gin.Context) fwsvc.ClientSource {
	return fwsvc.ClientSource{ClientIP: c.ClientIP(), PeerIP: c.RemoteIP()}
}

// ServiceRuleList GET /firewall/service-rule/list（admin+readonly）。
func (h *Handler) ServiceRuleList(c *gin.Context) {
	data, err := h.svc.ServiceRuleList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// CreateServiceRule POST /firewall/service-rule/create（admin+CSRF）。
func (h *Handler) CreateServiceRule(c *gin.Context) {
	var req serviceRuleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	var source string
	if req.Source != nil {
		source = *req.Source
	}
	data, err := h.svc.CreateServiceRule(c.Request.Context(), id, fwsvc.CreateServiceParams{
		Service: req.Service, Source: source,
		Action: req.Action, ConfirmDanger: req.ConfirmDanger,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// DeleteServiceRule POST /firewall/service-rule/delete（admin+CSRF）。
func (h *Handler) DeleteServiceRule(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.DeleteServiceRule(c.Request.Context(), id, req.RuleKey, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// AddressRuleList GET /firewall/address-rule/list（admin+readonly）：query
// {action?} 多值逗号分隔；isClientSource 按当前请求者来源计算（D-16）。
func (h *Handler) AddressRuleList(c *gin.Context) {
	data, err := h.svc.AddressRuleList(c.Request.Context(), clientSource(c), c.Query("action"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// CreateAddressRule POST /firewall/address-rule/create（admin+CSRF）。
func (h *Handler) CreateAddressRule(c *gin.Context) {
	var req addressRuleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.CreateAddressRule(c.Request.Context(), id, clientSource(c),
		fwsvc.CreateAddressParams{
			Address: req.Address, Action: req.Action, ConfirmDanger: req.ConfirmDanger,
		})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// DeleteAddressRule POST /firewall/address-rule/delete（admin+CSRF）。
func (h *Handler) DeleteAddressRule(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.DeleteAddressRule(c.Request.Context(), id, clientSource(c), req.RuleKey, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// ZoneList GET /firewall/zone/list（admin+readonly）。
func (h *Handler) ZoneList(c *gin.Context) {
	data, err := h.svc.ZoneList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// SetDefaultZone POST /firewall/zone/set-default（admin+CSRF）。
func (h *Handler) SetDefaultZone(c *gin.Context) {
	var req zoneSetDefaultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.SetDefaultZone(c.Request.Context(), id, fwsvc.SetDefaultZoneParams{
		Zone: req.Zone, ConfirmDanger: req.ConfirmDanger,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// BindInterface POST /firewall/zone/bind-interface（admin+CSRF）。
func (h *Handler) BindInterface(c *gin.Context) {
	var req zoneBindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, bindError(err))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.BindInterface(c.Request.Context(), id, fwsvc.BindInterfaceParams{
		Zone: req.Zone, Interface: req.Interface, ConfirmDanger: req.ConfirmDanger,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}
