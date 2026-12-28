package panel

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

// 侧栏菜单显示偏好（v0.8.2，api-panel-core.md v3.11 D-P35/D-P36 / FR-25）：
// 按账号存 user_pref 表键 panel.hiddenMenus，值为 JSON 字符串数组（元素为
// MenuRegistry 菜单 Key，去重、字典序升序）。与 panel.theme / panel.palette /
// panel.lang 同表同口径（PrefStore 接口 / store/monitoring.PrefRepo），零 DDL
// 零迁移；不写审计、不新增权限键。
const (
	// MenuPrefsKey 是菜单显示偏好在 user_pref 表中的键（MENU_PREFS_KEY）。
	MenuPrefsKey = "panel.hiddenMenus"
	// MenuPrefsProtectedKey 是永不可隐藏的菜单 Key（MENU_PREFS_PROTECTED_KEY）：
	// 面板设置入口固定显示，确保用户随时能回来恢复隐藏项。
	MenuPrefsProtectedKey = "panel-settings"
	// MenuPrefsValueMaxBytes 是偏好值序列化 JSON 文本大小上限
	// （MENU_PREFS_VALUE_MAX_BYTES，沿迁移 028「值=JSON 文本 ≤4KB」口径）。
	MenuPrefsValueMaxBytes = 4096
)

// MenuPrefsView 是 GET /panel/menu-prefs/get 与 POST /panel/menu-prefs/update
// 的响应（两者同形）：hidden 为去重、字典序升序的隐藏菜单 Key 列表（恒为
// 数组，空时 [] 非 null）；explicit 表示是否存在合法账号偏好记录。
type MenuPrefsView struct {
	Hidden   []string `json:"hidden"`
	Explicit bool     `json:"explicit"`
}

// UpdateMenuPrefsRequest 是 POST /panel/menu-prefs/update 的入参（字段形态由
// handler 绑定：Hidden 为提交的隐藏 Key 列表——普通保存须非 nil；ClearAll=true
// 时 Hidden 须为 nil 或空数组，表示清空本账号全部隐藏项（含暂不可见已存项））。
type UpdateMenuPrefsRequest struct {
	Hidden   []string
	ClearAll bool
}

// MenuPrefs 读取该账号的侧栏菜单隐藏偏好（GET /panel/menu-prefs/get）：
// 无记录 / 非 JSON 字符串数组 / 损坏 → hidden:[] 且 explicit:false（按空数组
// 「全部显示」回落）；合法数组 → 清洗（丢弃未在菜单注册表登记与 panel-settings
// 的项，保留已登记但当前账号暂不可见的 Key）后去重、字典序升序，explicit:true
// （即使清洗后为空）；读库失败 → INTERNAL。
func (s *Service) MenuPrefs(ctx context.Context, id *authsvc.Identity) (*MenuPrefsView, error) {
	if id == nil {
		return nil, errcode.ErrUnauthenticated
	}
	view := &MenuPrefsView{Hidden: []string{}, Explicit: false}
	if s.prefs == nil {
		return view, nil
	}
	raw, ok, err := s.prefs.GetPref(ctx, id.UserID, MenuPrefsKey)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if !ok {
		return view, nil
	}
	list, valid := parseHiddenMenus(raw)
	if !valid {
		return view, nil
	}
	view.Hidden = cleanHiddenMenus(list, s.menus.RegisteredKeys())
	view.Explicit = true
	return view, nil
}

// UpdateMenuPrefs 保存该账号的侧栏菜单隐藏偏好（POST /panel/menu-prefs/update）：
// 逐项须在当前账号可见菜单集（与 /panel/menu/list 同源，分组与子项均计入）、
// 在菜单注册表登记、且非 panel-settings；重复 Key 去重接受；合并旧列表中
// 「已登记且当前账号暂不可见」的保留项（去重 + 字典序）；clearAll=true 清空
// 全部（含暂不可见已存项）；序列化 JSON 超 4096 字节拒绝；单键原子写，写失败
// INTERNAL 且原偏好保持。不写审计。
func (s *Service) UpdateMenuPrefs(ctx context.Context, id *authsvc.Identity, req UpdateMenuPrefsRequest) (*MenuPrefsView, error) {
	if id == nil {
		return nil, errcode.ErrUnauthenticated
	}
	if req.ClearAll && len(req.Hidden) > 0 {
		return nil, invalid(errcode.Field("hidden", "clearAll 为 true 时 hidden 须为空数组或省略", "hidden must be empty or omitted when clearAll is true"))
	}
	if !req.ClearAll && req.Hidden == nil {
		return nil, invalid(errcode.Field("hidden", "hidden 必填且须为字符串数组", "hidden is required and must be an array of strings"))
	}
	if s.prefs == nil {
		return nil, errcode.ErrInternal
	}
	registered := s.menus.RegisteredKeys()
	visible := s.visibleMenuKeys(id.Role, id.Permissions)
	if !req.ClearAll {
		for _, key := range req.Hidden {
			if key == MenuPrefsProtectedKey {
				return nil, invalidMenuKey()
			}
			if _, ok := registered[key]; !ok {
				return nil, invalidMenuKey()
			}
			if _, ok := visible[key]; !ok {
				return nil, invalidMenuKey()
			}
		}
	}
	// 读旧隐藏列表（同 GET 清洗规则）；读库失败 INTERNAL。
	raw, ok, err := s.prefs.GetPref(ctx, id.UserID, MenuPrefsKey)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	next := make([]string, 0)
	if !req.ClearAll {
		// 保留旧列表中「已登记且当前账号暂不可见」的 Key（权限变化不自动
		// 清除偏好，D2 口径-3）；未登记与 panel-settings 项丢弃。
		preserved := make([]string, 0)
		if ok {
			if old, valid := parseHiddenMenus(raw); valid {
				for _, key := range cleanHiddenMenus(old, registered) {
					if _, vis := visible[key]; !vis {
						preserved = append(preserved, key)
					}
				}
			}
		}
		next = mergeSortedUnique(req.Hidden, preserved)
	}
	data, err := json.Marshal(next)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if len(data) > MenuPrefsValueMaxBytes {
		return nil, invalid(errcode.Field("hidden", "隐藏菜单列表超出大小上限", "Hidden menu list exceeds the size limit"))
	}
	if err := s.prefs.PutPref(ctx, id.UserID, MenuPrefsKey, string(data)); err != nil {
		return nil, errcode.ErrInternal
	}
	return &MenuPrefsView{Hidden: next, Explicit: true}, nil
}

// visibleMenuKeys 当前账号在 /panel/menu/list 可见的菜单 Key 集（TreeFor 拍平，
// 分组与子项均计入；v3.11 校验与保留判定与 GET /panel/menu/list 同源）。
func (s *Service) visibleMenuKeys(role string, permissions []string) map[string]struct{} {
	out := make(map[string]struct{})
	flattenMenuKeys(s.menus.TreeFor(role, permissions), out)
	return out
}

// parseHiddenMenus 严格解析存储的偏好值为字符串数组：仅接受 JSON 字符串数组
// （null / 非数组 / 含非字符串元素均视为损坏，返回 false）。
func parseHiddenMenus(raw string) ([]string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed[0] != '[' {
		return nil, false
	}
	var elems []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &elems); err != nil {
		return nil, false
	}
	out := make([]string, 0, len(elems))
	for _, elem := range elems {
		et := strings.TrimSpace(string(elem))
		if et == "" || et[0] != '"' {
			return nil, false // 非字符串元素（含 null / 数字 / 布尔 / 对象 / 数组）
		}
		var str string
		if err := json.Unmarshal(elem, &str); err != nil {
			return nil, false
		}
		out = append(out, str)
	}
	return out, true
}

// cleanHiddenMenus 清洗隐藏列表：丢弃未在菜单注册表登记与 panel-settings 的
// 项，保留已登记但当前不可见的 Key；去重并按字典序升序（结果恒非 nil）。
func cleanHiddenMenus(list []string, registered map[string]struct{}) []string {
	set := make(map[string]struct{}, len(list))
	for _, key := range list {
		if key == MenuPrefsProtectedKey {
			continue
		}
		if _, ok := registered[key]; !ok {
			continue
		}
		set[key] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// mergeSortedUnique 合并多组 Key 并去重、按字典序升序输出（结果恒非 nil）。
func mergeSortedUnique(groups ...[]string) []string {
	set := make(map[string]struct{})
	for _, group := range groups {
		for _, key := range group {
			set[key] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// invalidMenuKey 构造隐藏 Key 校验失败（AUTH_012 fields field=hidden）。
func invalidMenuKey() *errcode.Error {
	return invalid(errcode.Field("hidden", "不能隐藏面板设置或无权访问的菜单项", "Cannot hide panel settings or a menu item you cannot access"))
}
