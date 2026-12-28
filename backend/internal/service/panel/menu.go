package panel

import (
	"sort"
	"sync"

	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// MenuItem 是构建期菜单登记项（D-P07：模块以 {key,title,path,icon,order,
// visibility} 登记，GET /panel/menu/list 单一数据源，前端不硬编码菜单）。
// Visibility 为可见角色集合（admin/readonly）；空集视作 admin 专属
// （保守缺省，防误暴露）。v2.12：Permission 为菜单所需权限键（新登记项声明；
// 无 Permission 的旧项回退按 Visibility 判定）。
type MenuItem struct {
	Key        string
	Title      string
	Path       string
	Icon       string
	Order      int
	Permission string
	Visibility []string
	Children   []MenuItem
}

// MenuNode 是菜单树下发节点（api 4.1.4：data.items 项；不含 visibility——
// 可见性即服务端判定，readonly 客户端不接触 admin 菜单定义，ADR-018）。
type MenuNode struct {
	Key      string     `json:"key"`
	Title    string     `json:"title"`
	Path     string     `json:"path"`
	Icon     string     `json:"icon"`
	Order    int        `json:"order"`
	Children []MenuNode `json:"children"`
}

// MenuRegistry 是构建期菜单登记表（ModuleMenuRegistry，api §5.1 被依赖
// 契约）：main 装配阶段各模块 Register 登记；运行期 Tree 按角色过滤下发。
type MenuRegistry struct {
	mu    sync.RWMutex
	items []MenuItem
}

// NewMenuRegistry 构造空登记表。
func NewMenuRegistry() *MenuRegistry { return &MenuRegistry{} }

// Register 登记菜单项（构建期调用；锁保护为防御性设计——运行期注册同样
// 安全，但不鼓励绕过装配期登记）。
func (r *MenuRegistry) Register(items ...MenuItem) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, items...)
}

// Tree 按 role 过滤构建菜单树：admin=全量；readonly=仅 visibility 含
// readonly 的查看类节点（D-P07）。同级按 Order 升序、Key 字典序稳定排序；
// 节点被过滤时其子树一并隐藏。
func (r *MenuRegistry) Tree(role string) []MenuNode {
	return r.TreeFor(role, nil)
}

// TreeFor 按有效权限过滤构建菜单树（v2.12 D-19）：有 Permission 的节点按
// Identity.Has 语义判定（admin 通配）；无 Permission 的旧项回退按 Visibility
// 判定（内置 admin/readonly 与现状一致）；自定义角色对无 Permission 且
// Visibility 同时含 admin/readonly 的自助项可见。
func (r *MenuRegistry) TreeFor(role string, permissions []string) []MenuNode {
	r.mu.RLock()
	items := make([]MenuItem, len(r.items))
	copy(items, r.items)
	r.mu.RUnlock()
	nodes := filterMenu(items, role, permissions)
	sortMenu(nodes)
	return nodes
}

// filterMenu 递归过滤可见节点（children 深拷贝，不复用登记切片）。
func filterMenu(items []MenuItem, role string, permissions []string) []MenuNode {
	var out []MenuNode
	for _, it := range items {
		if !menuVisible(it, role, permissions) {
			continue
		}
		node := MenuNode{Key: it.Key, Title: it.Title, Path: it.Path, Icon: it.Icon, Order: it.Order}
		if children := filterMenu(it.Children, role, permissions); len(children) > 0 {
			node.Children = children
		} else if len(it.Children) > 0 && it.Path == "" {
			continue // 分组子项全部被过滤时隐藏空分组
		}
		out = append(out, node)
	}
	return out
}

func menuVisible(it MenuItem, role string, permissions []string) bool {
	if role == storeauth.RoleAdmin {
		return true
	}
	if it.Permission != "" {
		if permissions != nil {
			for _, p := range permissions {
				if p == it.Permission {
					return true
				}
			}
			return false
		}
		if role == storeauth.RoleReadonly {
			for _, p := range authsvc.ReadonlyPermissions() {
				if p == it.Permission {
					return true
				}
			}
		}
		return false
	}
	if visibleTo(it.Visibility, role) {
		return true
	}
	// 自定义角色：无 Permission 且同时声明 admin+readonly 的旧项视为自助可见。
	if role != storeauth.RoleReadonly && hasBothBuiltinVisibility(it.Visibility) {
		return true
	}
	return false
}

func hasBothBuiltinVisibility(visibility []string) bool {
	hasAdmin, hasRO := false, false
	for _, v := range visibility {
		switch v {
		case storeauth.RoleAdmin:
			hasAdmin = true
		case storeauth.RoleReadonly:
			hasRO = true
		}
	}
	return hasAdmin && hasRO
}

// visibleTo 判定可见性：admin 全量（D-P07）；其余角色须显式列入。
func visibleTo(visibility []string, role string) bool {
	if role == storeauth.RoleAdmin {
		return true
	}
	for _, v := range visibility {
		if v == role {
			return true
		}
	}
	return false
}

func sortMenu(nodes []MenuNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Order != nodes[j].Order {
			return nodes[i].Order < nodes[j].Order
		}
		return nodes[i].Key < nodes[j].Key
	})
	for _, n := range nodes {
		if len(n.Children) > 0 {
			sortMenu(n.Children)
		}
	}
}

// RegisteredKeys 返回登记表中全部已登记 Key 的集合（分组与子项均计入、
// 不按可见性过滤；空 Key 忽略）。v3.11 菜单显示偏好读取清洗与保存合并
// 使用（D-P35：丢弃未登记项，保留已登记但当前不可见项）。
func (r *MenuRegistry) RegisteredKeys() map[string]struct{} {
	r.mu.RLock()
	items := make([]MenuItem, len(r.items))
	copy(items, r.items)
	r.mu.RUnlock()
	out := make(map[string]struct{})
	collectRegisteredKeys(items, out)
	return out
}

func collectRegisteredKeys(items []MenuItem, out map[string]struct{}) {
	for _, it := range items {
		if it.Key != "" {
			out[it.Key] = struct{}{}
		}
		collectRegisteredKeys(it.Children, out)
	}
}

// flattenMenuKeys 拍平菜单树节点 Key（分组与子项均计入；v3.11 保存校验
// 的「当前账号可见菜单集」与 /panel/menu/list 同源，D-P35）。
func flattenMenuKeys(nodes []MenuNode, out map[string]struct{}) {
	for _, n := range nodes {
		if n.Key != "" {
			out[n.Key] = struct{}{}
		}
		flattenMenuKeys(n.Children, out)
	}
}

// MenuList GET /panel/menu/list 的数据组装（构建期登记派生，无 IO）。
func (s *Service) MenuList(role string) []MenuNode {
	return s.menus.Tree(role)
}

// MenuListFor 按有效权限集过滤菜单（v2.12；handler 传入 Identity 的 Role 与
// Permissions 同源解析结果）。
func (s *Service) MenuListFor(role string, permissions []string) []MenuNode {
	return s.menus.TreeFor(role, permissions)
}
