package panel

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/dougong/dougong/backend/internal/api/middleware"
	"github.com/dougong/dougong/backend/internal/api/response"
	"github.com/dougong/dougong/backend/internal/errcode"
	panelsvc "github.com/dougong/dougong/backend/internal/service/panel"
	"github.com/gin-gonic/gin"
)

// menuprefs_handler.go 是侧栏菜单显示偏好两接口的薄壳（api-panel-core.md
// v3.11 D-P35/D-P36）：GET /panel/menu-prefs/get 与 POST /panel/menu-prefs/update。
// 两接口登录会话即可（admin / readonly / 自定义角色均只读写本人偏好，不挂
// RequirePerm），POST 另需 CSRF；不写审计。

// MenuPrefsGet GET /panel/menu-prefs/get（登录会话即可）：该账号的侧栏菜单
// 隐藏列表 {hidden, explicit}（无记录/损坏按空数组「全部显示」回落）。
func (h *Handler) MenuPrefsGet(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	view, err := h.svc.MenuPrefs(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// MenuPrefsUpdate POST /panel/menu-prefs/update（登录会话 + CSRF）：保存该账号
// 的侧栏菜单隐藏列表（hidden 普通保存 / clearAll 显示全部；响应为合并保留项后
// 的完整有效列表）。
func (h *Handler) MenuPrefsUpdate(c *gin.Context) {
	id, ok := middleware.Identity(c)
	if !ok {
		response.FailWith(c, errcodeUnauthenticated())
		return
	}
	req, ferr := bindMenuPrefsUpdate(c)
	if ferr != nil {
		response.Fail(c, ferr)
		return
	}
	view, err := h.svc.UpdateMenuPrefs(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, view)
}

// bindMenuPrefsUpdate 绑定 `{hidden:string[], clearAll?:boolean}`（v3.11 校验
// 顺序 ①②）：JSON 语法错误 → AUTH_012 field=body；hidden 缺失 / null / 非数组 /
// 元素非字符串 → field=hidden；clearAll 非布尔 → field=clearAll；clearAll=true
// 时 hidden 须缺省或为空数组（否则 field=hidden）。语义校验（可见性 / 注册表 /
// panel-settings / 大小上限 / 合并）归 service 层。
func bindMenuPrefsUpdate(c *gin.Context) (panelsvc.UpdateMenuPrefsRequest, *errcode.Error) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 64<<10))
	if err != nil {
		return panelsvc.UpdateMenuPrefsRequest{}, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求体读取失败", "Failed to read request body"))
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed[0] != '{' {
		return panelsvc.UpdateMenuPrefsRequest{}, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求体不是合法的 JSON", "Request body is not valid JSON"))
	}
	var body struct {
		Hidden   json.RawMessage `json:"hidden"`
		ClearAll json.RawMessage `json:"clearAll"`
	}
	if jerr := json.Unmarshal([]byte(trimmed), &body); jerr != nil {
		return panelsvc.UpdateMenuPrefsRequest{}, errcode.ErrValidation.WithFields(errcode.Field(
			"body", "请求体不是合法的 JSON", "Request body is not valid JSON"))
	}

	var fieldErrs []errcode.FieldError

	// clearAll：可选布尔；携带时须为 true/false（null 等非布尔 → field=clearAll）。
	clearAll := false
	clearAllInvalid := false
	if len(body.ClearAll) > 0 {
		switch strings.TrimSpace(string(body.ClearAll)) {
		case "true":
			clearAll = true
		case "false":
			clearAll = false
		default:
			clearAllInvalid = true
		}
	}

	// hidden：字符串数组（缺失 / null / 非数组 / 元素非字符串 → field=hidden）。
	hiddenPresent := len(body.Hidden) > 0
	hiddenShapeInvalid := false
	var hidden []string
	if hiddenPresent {
		ht := strings.TrimSpace(string(body.Hidden))
		if ht == "" || ht == "null" || ht[0] != '[' {
			hiddenShapeInvalid = true
		} else {
			var elems []json.RawMessage
			if jerr := json.Unmarshal([]byte(ht), &elems); jerr != nil {
				hiddenShapeInvalid = true
			} else {
				hidden = make([]string, 0, len(elems))
				for _, elem := range elems {
					et := strings.TrimSpace(string(elem))
					if et == "" || et[0] != '"' {
						hiddenShapeInvalid = true
						break
					}
					var s string
					if jerr := json.Unmarshal(elem, &s); jerr != nil {
						hiddenShapeInvalid = true
						break
					}
					hidden = append(hidden, s)
				}
			}
		}
	}

	switch {
	case hiddenShapeInvalid:
		fieldErrs = append(fieldErrs, errcode.Field("hidden", "hidden 须为字符串数组", "hidden must be an array of strings"))
	case !hiddenPresent && !clearAll:
		fieldErrs = append(fieldErrs, errcode.Field("hidden", "hidden 必填且须为字符串数组", "hidden is required and must be an array of strings"))
	}
	if clearAllInvalid {
		fieldErrs = append(fieldErrs, errcode.Field("clearAll", "clearAll 须为布尔值", "clearAll must be a boolean"))
	}
	if !hiddenShapeInvalid && clearAll && hiddenPresent && len(hidden) > 0 {
		fieldErrs = append(fieldErrs, errcode.Field("hidden", "clearAll 为 true 时 hidden 须为空数组或省略", "hidden must be empty or omitted when clearAll is true"))
	}
	if len(fieldErrs) > 0 {
		return panelsvc.UpdateMenuPrefsRequest{}, errcode.ErrValidation.WithFields(fieldErrs...)
	}
	if clearAll {
		return panelsvc.UpdateMenuPrefsRequest{ClearAll: true}, nil
	}
	return panelsvc.UpdateMenuPrefsRequest{Hidden: hidden}, nil
}
