package firewall

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	fwsvc "github.com/dougong/dougong/backend/internal/service/firewall"
	"github.com/gin-gonic/gin"
)

// handler_v12.go 是 v1.2 新增 17 接口（6 读 + 11 写）的传输层薄壳：
// 严格 JSON 绑定（D-30 请求一律拒绝未知字段）→ service → 包络响应。

func decodeStrictJSON(c *gin.Context, dst any) error {
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON value")
		}
		return err
	}
	return nil
}

func bindStrict(c *gin.Context, dst any) bool {
	if err := decodeStrictJSON(c, dst); err != nil {
		response.Fail(c, bindError(err))
		return false
	}
	return true
}

// ---------- GET（6） ----------

func (h *Handler) ForwardRuleList(c *gin.Context) {
	data, err := h.svc.ForwardRuleList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) MasqueradeStatus(c *gin.Context) {
	data, err := h.svc.MasqueradeStatus(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) IcmpRuleList(c *gin.Context) {
	data, err := h.svc.IcmpRuleList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) OutboundRuleList(c *gin.Context) {
	data, err := h.svc.OutboundRuleList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) GeoRuleList(c *gin.Context) {
	data, err := h.svc.GeoRuleList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) AppRuleList(c *gin.Context) {
	data, err := h.svc.AppRuleList(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// ---------- POST（11） ----------

type forwardCreateRequest struct {
	Port          string `json:"port"`
	Protocol      string `json:"protocol"`
	ToPort        string `json:"toPort"`
	ToAddr        string `json:"toAddr"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

func (h *Handler) CreateForwardRule(c *gin.Context) {
	var req forwardCreateRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.CreateForwardRule(c.Request.Context(), id, fwsvc.ForwardCreateParams{
		Port: req.Port, Protocol: req.Protocol, ToPort: req.ToPort,
		ToAddr: req.ToAddr, ConfirmDanger: req.ConfirmDanger,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) DeleteForwardRule(c *gin.Context) {
	var req deleteRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.DeleteForwardRule(c.Request.Context(), id, req.RuleKey, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

type masqueradeSetRequest struct {
	Enabled       *bool `json:"enabled"`
	ConfirmDanger bool  `json:"confirmDanger"`
}

func (h *Handler) SetMasquerade(c *gin.Context) {
	var req masqueradeSetRequest
	if !bindStrict(c, &req) {
		return
	}
	if req.Enabled == nil {
		response.Fail(c, errcode.ErrValidation.WithFields(errcode.Field(
			"enabled", "enabled 必填", "enabled is required")))
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.SetMasquerade(c.Request.Context(), id, *req.Enabled, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

type icmpCreateRequest struct {
	IcmpType      string `json:"icmpType"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

func (h *Handler) CreateIcmpRule(c *gin.Context) {
	var req icmpCreateRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.CreateIcmpRule(c.Request.Context(), id, req.IcmpType, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) DeleteIcmpRule(c *gin.Context) {
	var req deleteRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.DeleteIcmpRule(c.Request.Context(), id, req.RuleKey, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

type outboundCreateRequest struct {
	Port          string `json:"port"`
	Protocol      string `json:"protocol"`
	Destination   string `json:"destination"`
	Action        string `json:"action"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

func (h *Handler) CreateOutboundRule(c *gin.Context) {
	var req outboundCreateRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.CreateOutboundRule(c.Request.Context(), id, fwsvc.OutboundCreateParams{
		Port: req.Port, Protocol: req.Protocol, Destination: req.Destination,
		Action: req.Action, ConfirmDanger: req.ConfirmDanger,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) DeleteOutboundRule(c *gin.Context) {
	var req deleteRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.DeleteOutboundRule(c.Request.Context(), id, req.RuleKey, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

type geoCreateRequest struct {
	CountryCode   string `json:"countryCode"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

func (h *Handler) CreateGeoRule(c *gin.Context) {
	var req geoCreateRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.GeoRuleCreate(c.Request.Context(), id, clientSource(c), req.CountryCode, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) DeleteGeoRule(c *gin.Context) {
	var req deleteRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.GeoRuleDelete(c.Request.Context(), id, clientSource(c), req.RuleKey, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

type appCreateRequest struct {
	App           string `json:"app"`
	Source        string `json:"source"`
	Action        string `json:"action"`
	ConfirmDanger bool   `json:"confirmDanger"`
}

func (h *Handler) CreateAppRule(c *gin.Context) {
	var req appCreateRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.CreateAppRule(c.Request.Context(), id, fwsvc.AppCreateParams{
		App: req.App, Source: req.Source, Action: req.Action, ConfirmDanger: req.ConfirmDanger,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) DeleteAppRule(c *gin.Context) {
	var req deleteRequest
	if !bindStrict(c, &req) {
		return
	}
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcode.ErrUnauthenticated)
		return
	}
	data, err := h.svc.DeleteAppRule(c.Request.Context(), id, req.RuleKey, req.ConfirmDanger)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}
