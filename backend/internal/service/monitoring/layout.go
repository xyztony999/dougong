package monitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// ---- 概览布局偏好（api-monitoring v1.3：GET/PUT /monitoring/layout）----
//
// D0：d0-clarification-monitoring-layout-2026-12-10.md（用户拍板：卡片+模块入口两级
// 可自定义；存库按用户迁移 028 user_pref；拖拽为主、上移/下移按钮兜底）。偏好是
// **视图偏好**（非安全相关、非共享配置）：不写审计、不入 metric 领域对象；admin 与
// readonly 同权读写各自的布局（ADR-018 全可看的延伸）。

// PrefKeyLayout user_pref 的布局键（store/monitoring.PrefRepo 消费）。
const PrefKeyLayout = "monitoring.layout"

// LayoutValueMaxBytes 布局 JSON 体积上限（写入前拒绝，防滥用）。
// v1.4 起含说明卡正文，上限从 4KB 放到 16KB。
const LayoutValueMaxBytes = 16 * 1024

const (
	layoutNoteMax       = 8
	layoutTitleMaxRunes = 32
	layoutBodyMaxRunes  = 500
)

// noteIDPattern 说明卡 id：n + 16 位小写十六进制，由前端生成。
var noteIDPattern = regexp.MustCompile(`^n[0-9a-f]{16}$`)

// LayoutV 当前布局契约版本（前端持久化结构演进时递增，服务端只接受 1）。
const LayoutV = 1

// layoutCardIDs 卡片白名单（三栏拆卡后的四张卡）；数组顺序=默认展示顺序。
var layoutCardIDs = []string{"compute", "storage", "system", "processes"}

// layoutModuleIDs 统计条模块入口白名单（ResourceBar 的 key；隐藏≠权限变更）。
var layoutModuleIDs = []string{"sites", "databases", "containers", "apps", "envs"}

// LayoutItem 布局单项。系统卡与模块入口只有 id + hidden。
// 说明卡 kind=note（title 必填，body 可空）；快捷入口 kind=shortcut（target 为页面路径）。
// cards 数组顺序即展示顺序，自定义卡与系统卡排在一起。
type LayoutItem struct {
	ID     string `json:"id"`
	Hidden bool   `json:"hidden"`
	Kind   string `json:"kind,omitempty"`
	Title  string `json:"title,omitempty"`
	Body   string `json:"body,omitempty"`
	Target string `json:"target,omitempty"`
}

// layoutShortcut 可钉到概览上的页面（与前端 MONITOR_SHORTCUTS 同路径、同 id）。
type layoutShortcut struct {
	Target string
	ID     string
}

var layoutShortcuts = []layoutShortcut{
	{"/monitoring/history", "smonitoringhistory"},
	{"/sites", "ssites"},
	{"/certificates", "scertificates"},
	{"/databases", "sdatabases"},
	{"/db-tools", "sdbtools"},
	{"/docker", "sdocker"},
	{"/files", "sfiles"},
	{"/files/trash", "sfilestrash"},
	{"/services", "sservices"},
	{"/firewall", "sfirewall"},
	{"/cron", "scron"},
	{"/cron/backup", "scronbackup"},
	{"/env", "senv"},
	{"/settings", "ssettings"},
	{"/about", "sabout"},
	{"/users", "susers"},
	{"/sessions", "ssessions"},
	{"/audit-logs", "sauditlogs"},
}

// LayoutData 布局契约（GET 响应 data 与 PUT 请求体同形；v=1）。
type LayoutData struct {
	V       int          `json:"v"`
	Cards   []LayoutItem `json:"cards"`
	Modules []LayoutItem `json:"modules"`
}

// PrefStore 用户偏好仓库契约（store/monitoring.PrefRepo 实现；测试可注入内存实现）。
type PrefStore interface {
	GetPref(ctx context.Context, userID int64, key string) (string, bool, error)
	PutPref(ctx context.Context, userID int64, key, value string) error
}

// defaultsLayout 全显默认序（无偏好时的返回形态；新用户零迁移数据即为该形态）。
func defaultsLayout() *LayoutData {
	cards := make([]LayoutItem, 0, len(layoutCardIDs))
	for _, id := range layoutCardIDs {
		cards = append(cards, LayoutItem{ID: id})
	}
	modules := make([]LayoutItem, 0, len(layoutModuleIDs))
	for _, id := range layoutModuleIDs {
		modules = append(modules, LayoutItem{ID: id})
	}
	return &LayoutData{V: LayoutV, Cards: cards, Modules: modules}
}

// GetLayout 读取用户布局（GET /monitoring/layout；无偏好 → 全显默认序）。
// prefs 未注入属装配缺陷（main 必注入）→ INTERNAL 脱敏返回；存量值损坏时按
// 无偏好处理回默认（视图偏好可丢弃，不阻塞页面）。
func (s *Service) GetLayout(ctx context.Context, userID int64) (*LayoutData, error) {
	if s.prefs == nil {
		return nil, errcode.ErrInternal
	}
	raw, found, err := s.prefs.GetPref(ctx, userID, PrefKeyLayout)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	if !found {
		return defaultsLayout(), nil
	}
	data, lerr := decodeLayout([]byte(raw))
	if lerr != nil {
		return defaultsLayout(), nil
	}
	return data, nil
}

// SetLayout 校验并保存用户布局（PUT /monitoring/layout）：体积 ≤16KB、v=1、
// 四张系统卡各一次，说明卡与快捷入口按规则附加——任何不合法 → AUTH_012
// 字段级（field 指明位置）；校验通过后归一化（modules 按白名单序重排）并落库。
// 成功返回归一化后的布局（前端以其为准即时生效）。
func (s *Service) SetLayout(ctx context.Context, userID int64, raw []byte) (*LayoutData, error) {
	if s.prefs == nil {
		return nil, errcode.ErrInternal
	}
	if len(raw) > LayoutValueMaxBytes {
		return nil, errValidation("body",
			fmt.Sprintf("布局超过 %d 字节上限", LayoutValueMaxBytes),
			fmt.Sprintf("Layout exceeds the %d-byte limit", LayoutValueMaxBytes))
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var wire LayoutData
	if err := dec.Decode(&wire); err != nil {
		return nil, errValidation("body", "布局 JSON 不合法或含未知字段",
			"Layout JSON is invalid or contains unknown fields")
	}
	if err := validateLayout(&wire); err != nil {
		return nil, err
	}
	normalized := normalizeLayout(&wire)
	stored, merr := json.Marshal(normalized)
	if merr != nil {
		return nil, errcode.ErrInternal
	}
	if err := s.prefs.PutPref(ctx, userID, PrefKeyLayout, string(stored)); err != nil {
		return nil, errcode.ErrInternal
	}
	return normalized, nil
}

// decodeLayout 解码存量偏好（形状校验同写入，失败即视为无偏好）。
func decodeLayout(raw []byte) (*LayoutData, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var data LayoutData
	if err := dec.Decode(&data); err != nil {
		return nil, err
	}
	if err := validateLayout(&data); err != nil {
		return nil, err
	}
	return normalizeLayout(&data), nil
}

// validateLayout 白名单与全量校验：v=1；四张系统卡各出现一次；
// 说明卡与快捷入口可附加在 cards 里；模块五个全量各一次。
func validateLayout(l *LayoutData) error {
	if l.V != LayoutV {
		return errValidation("v", fmt.Sprintf("布局版本须为 %d", LayoutV),
			fmt.Sprintf("Layout version must be %d", LayoutV))
	}
	if err := validateCards(l.Cards); err != nil {
		return err
	}
	return validateItems(l.Modules, layoutModuleIDs, "modules")
}

// validateCards 系统卡必须四张各一次；说明卡与快捷入口按各自规则附加。
func validateCards(items []LayoutItem) error {
	builtinKnown := make(map[string]bool, len(layoutCardIDs))
	for _, id := range layoutCardIDs {
		builtinKnown[id] = true
	}
	shortcutByTarget := make(map[string]string, len(layoutShortcuts))
	for _, s := range layoutShortcuts {
		shortcutByTarget[s.Target] = s.ID
	}
	seen := make(map[string]bool, len(items))
	builtinSeen := make(map[string]bool, len(layoutCardIDs))
	notes := 0
	for _, it := range items {
		if it.ID == "" || seen[it.ID] {
			return errValidation("cards", "条目 id 为空或重复："+it.ID,
				"Item id is empty or duplicated: "+it.ID)
		}
		seen[it.ID] = true
		kind := it.Kind
		if kind == "" {
			kind = "builtin"
		}
		switch kind {
		case "builtin":
			if !builtinKnown[it.ID] {
				return errValidation("cards", "未知条目 id："+it.ID,
					"Unknown item id: "+it.ID)
			}
			if it.Title != "" || it.Body != "" || it.Target != "" {
				return errValidation("cards", "系统卡片不能带标题、正文或页面",
					"System cards cannot have a title, body, or target")
			}
			builtinSeen[it.ID] = true
		case "note":
			notes++
			if notes > layoutNoteMax {
				return errValidation("cards", fmt.Sprintf("说明卡最多 %d 张", layoutNoteMax),
					fmt.Sprintf("At most %d note cards are allowed", layoutNoteMax))
			}
			if !noteIDPattern.MatchString(it.ID) {
				return errValidation("cards", "说明卡 id 不合法", "Invalid note card id")
			}
			title := trimLayoutText(it.Title)
			if title == "" || utf8.RuneCountInString(title) > layoutTitleMaxRunes || containsLineBreak(title) {
				return errValidation("cards", fmt.Sprintf("说明卡标题须为 1～%d 个字", layoutTitleMaxRunes),
					fmt.Sprintf("Note card title must be 1 to %d characters", layoutTitleMaxRunes))
			}
			if utf8.RuneCountInString(it.Body) > layoutBodyMaxRunes {
				return errValidation("cards", fmt.Sprintf("说明卡正文最多 %d 个字", layoutBodyMaxRunes),
					fmt.Sprintf("Note card body must be at most %d characters", layoutBodyMaxRunes))
			}
			if it.Target != "" {
				return errValidation("cards", "说明卡不能带页面", "Note cards cannot have a target")
			}
		case "shortcut":
			wantID, ok := shortcutByTarget[it.Target]
			if !ok || it.ID != wantID {
				return errValidation("cards", "快捷入口页面不在可选范围内",
					"Shortcut target is not in the allowed list")
			}
			if it.Title != "" || it.Body != "" {
				return errValidation("cards", "快捷入口不能自带标题或正文",
					"Shortcuts cannot have their own title or body")
			}
		default:
			return errValidation("cards", "未知卡片类型："+it.Kind,
				"Unknown card type: "+it.Kind)
		}
	}
	for _, id := range layoutCardIDs {
		if !builtinSeen[id] {
			return errValidation("cards", "缺少系统卡片："+id,
				"Missing system card: "+id)
		}
	}
	return nil
}

func trimLayoutText(s string) string {
	return strings.TrimSpace(s)
}

func containsLineBreak(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\r' {
			return true
		}
	}
	return false
}

// validateItems 通用校验：条目数与白名单一致、无未知 id、无重复 id
// （hidden 为布尔由 JSON 层保证）。
func validateItems(items []LayoutItem, whitelist []string, field string) error {
	if len(items) != len(whitelist) {
		return errValidation(field, fmt.Sprintf("须恰好包含 %d 个条目", len(whitelist)),
			fmt.Sprintf("Must contain exactly %d items", len(whitelist)))
	}
	known := make(map[string]bool, len(whitelist))
	for _, id := range whitelist {
		known[id] = true
	}
	seen := make(map[string]bool, len(items))
	for _, it := range items {
		if !known[it.ID] {
			return errValidation(field, "未知条目 id："+it.ID, "Unknown item id: "+it.ID)
		}
		if seen[it.ID] {
			return errValidation(field, "重复条目 id："+it.ID, "Duplicate item id: "+it.ID)
		}
		seen[it.ID] = true
	}
	return nil
}

// normalizeLayout 归一化：modules 按白名单序重排（顺序固定仅显隐），cards 保持
// 用户序（顺序即展示顺序）；返回值可安全落库与回显。
func normalizeLayout(l *LayoutData) *LayoutData {
	cards := make([]LayoutItem, 0, len(l.Cards))
	for _, it := range l.Cards {
		kind := it.Kind
		if kind == "" {
			kind = "builtin"
		}
		switch kind {
		case "note":
			cards = append(cards, LayoutItem{
				ID: it.ID, Hidden: it.Hidden, Kind: "note",
				Title: trimLayoutText(it.Title), Body: trimLayoutText(it.Body),
			})
		case "shortcut":
			cards = append(cards, LayoutItem{
				ID: it.ID, Hidden: it.Hidden, Kind: "shortcut", Target: it.Target,
			})
		default:
			cards = append(cards, LayoutItem{ID: it.ID, Hidden: it.Hidden})
		}
	}
	out := &LayoutData{
		V:       LayoutV,
		Cards:   cards,
		Modules: make([]LayoutItem, 0, len(l.Modules)),
	}
	byID := make(map[string]LayoutItem, len(l.Modules))
	for _, m := range l.Modules {
		byID[m.ID] = m
	}
	for _, id := range layoutModuleIDs {
		out.Modules = append(out.Modules, byID[id])
	}
	return out
}

// errValidation AUTH_012 字段级（本项目校验失败统一形态，R-14）。
func errValidation(field, zh, en string) error {
	return errcode.ErrValidation.WithFields(errcode.Field(field, zh, en))
}
