package monitoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// ---- 概览布局偏好校验与读写（api-monitoring v1.3，D0 用户拍板）----

// fakePrefs 内存偏好仓库（按 (userID, key) 隔离的确定性测试实现）。
type fakePrefs struct {
	data map[string]string
}

func newFakePrefs() *fakePrefs { return &fakePrefs{data: map[string]string{}} }

func prefKeyOf(userID int64, key string) string { return fmt.Sprintf("u%d|%s", userID, key) }

func (f *fakePrefs) GetPref(_ context.Context, userID int64, key string) (string, bool, error) {
	v, ok := f.data[prefKeyOf(userID, key)]
	return v, ok, nil
}

func (f *fakePrefs) PutPref(_ context.Context, userID int64, key, value string) error {
	f.data[prefKeyOf(userID, key)] = value
	return nil
}

func newLayoutService() *Service { return NewServiceWithPrefs(newFakePrefs()) }

func layoutJSON(v int, cards, modules string) string {
	return fmt.Sprintf(`{"v":%d,"cards":[%s],"modules":[%s]}`, v, cards, modules)
}

var allCardsJSON = `{"id":"compute","hidden":false},{"id":"storage","hidden":false},` +
	`{"id":"system","hidden":false},{"id":"processes","hidden":false}`
var allModulesJSON = `{"id":"sites","hidden":false},{"id":"databases","hidden":false},` +
	`{"id":"containers","hidden":false},{"id":"apps","hidden":false},{"id":"envs","hidden":false}`

// TestGetLayoutDefaults 无偏好 → 全显默认序（compute→storage→system→processes）。
func TestGetLayoutDefaults(t *testing.T) {
	svc := newLayoutService()
	data, err := svc.GetLayout(context.Background(), 1)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if data.V != LayoutV || len(data.Cards) != 4 || len(data.Modules) != 5 {
		t.Fatalf("默认布局形状: %+v", data)
	}
	for i, id := range layoutCardIDs {
		if data.Cards[i].ID != id || data.Cards[i].Hidden {
			t.Fatalf("默认卡序错: [%d]=%+v", i, data.Cards[i])
		}
	}
	for i, id := range layoutModuleIDs {
		if data.Modules[i].ID != id || data.Modules[i].Hidden {
			t.Fatalf("默认模块序错: [%d]=%+v", i, data.Modules[i])
		}
	}
}

// TestSetLayoutRoundTrip 合法布局保存→读回一致（含隐藏与用户序）。
func TestSetLayoutRoundTrip(t *testing.T) {
	svc := newLayoutService()
	ctx := context.Background()
	body := layoutJSON(1,
		`{"id":"system","hidden":false},{"id":"compute","hidden":true},{"id":"processes","hidden":false},{"id":"storage","hidden":false}`,
		allModulesJSON)
	saved, err := svc.SetLayout(ctx, 7, []byte(body))
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	if saved.Cards[0].ID != "system" || !saved.Cards[1].Hidden {
		t.Fatalf("归一化回显错: %+v", saved)
	}
	again, err := svc.GetLayout(ctx, 7)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(again.Cards) != 4 || again.Cards[0].ID != "system" || !again.Cards[1].Hidden {
		t.Fatalf("读回与保存不一致: %+v", again)
	}
}

// TestSetLayoutValidation 校验矩阵：未知字段 / 版本错 / 未知 id / 重复 id / 缺条目 /
// 非 JSON / 超体积 → AUTH_012 字段级。
func TestSetLayoutValidation(t *testing.T) {
	svc := newLayoutService()
	ctx := context.Background()
	cases := []struct {
		name  string
		body  string
		field string
	}{
		{"未知字段", `{"v":1,"cards":[],"modules":[],"extra":1}`, "body"},
		{"版本错", layoutJSON(2, allCardsJSON, allModulesJSON), "v"},
		{"未知卡 id", layoutJSON(1, `{"id":"compute","hidden":false},{"id":"nope","hidden":false},{"id":"system","hidden":false},{"id":"processes","hidden":false}`, allModulesJSON), "cards"},
		{"重复卡 id", layoutJSON(1, `{"id":"compute","hidden":false},{"id":"compute","hidden":false},{"id":"system","hidden":false},{"id":"processes","hidden":false}`, allModulesJSON), "cards"},
		{"缺模块条目", layoutJSON(1, allCardsJSON, `{"id":"sites","hidden":false}`), "modules"},
		{"非 JSON", `不是 JSON`, "body"},
	}
	for _, c := range cases {
		_, err := svc.SetLayout(ctx, 1, []byte(c.body))
		if err == nil {
			t.Fatalf("%s: 应拒绝", c.name)
		}
		if codeOf(err) != "AUTH_012" {
			t.Fatalf("%s: code = %s, want AUTH_012（%v）", c.name, codeOf(err), err)
		}
		if c.field == "v" {
			continue // v 的报错不带 fields
		}
		if !strings.Contains(fieldsOf(err), c.field) {
			t.Fatalf("%s: fields 未含 %s: %s", c.name, c.field, fieldsOf(err))
		}
	}
	// 超体积（>4096 字节的合法 JSON 填充）
	big := `{"v":1,"pad":"` + strings.Repeat("x", LayoutValueMaxBytes) + `","cards":[` + allCardsJSON + `],"modules":[` + allModulesJSON + `]}`
	_, err := svc.SetLayout(ctx, 1, []byte(big))
	if err == nil || codeOf(err) != "AUTH_012" {
		t.Fatalf("超体积应 AUTH_012: %v", err)
	}
}

// TestGetLayoutCorruptedFallsBack 存量值损坏 → 按无偏好回默认（视图偏好可丢弃）。
func TestGetLayoutCorruptedFallsBack(t *testing.T) {
	svc := newLayoutService()
	ctx := context.Background()
	if _, err := svc.SetLayout(ctx, 9, []byte(layoutJSON(1, allCardsJSON, allModulesJSON))); err != nil {
		t.Fatalf("set: %v", err)
	}
	prefs := svc.prefs.(*fakePrefs)
	for k := range prefs.data {
		prefs.data[k] = `{"v":1,"cards":"坏了"}`
	}
	data, err := svc.GetLayout(ctx, 9)
	if err != nil {
		t.Fatalf("损坏值不应报错: %v", err)
	}
	if len(data.Cards) != 4 || data.Cards[0].ID != "compute" {
		t.Fatalf("损坏值应回默认序: %+v", data)
	}
}

// TestLayoutUserIsolation 不同用户各自读写（A 的偏好对 B 不可见）。
func TestLayoutUserIsolation(t *testing.T) {
	svc := newLayoutService()
	ctx := context.Background()
	body := layoutJSON(1,
		`{"id":"system","hidden":true},{"id":"compute","hidden":false},{"id":"processes","hidden":false},{"id":"storage","hidden":false}`,
		allModulesJSON)
	if _, err := svc.SetLayout(ctx, 1, []byte(body)); err != nil {
		t.Fatalf("set A: %v", err)
	}
	data, err := svc.GetLayout(ctx, 2)
	if err != nil {
		t.Fatalf("get B: %v", err)
	}
	if data.Cards[0].ID != "compute" || data.Cards[0].Hidden {
		t.Fatalf("B 应拿默认序而非 A 的布局: %+v", data)
	}
}

// TestNilPrefsInternal 未装配仓库（构造缺陷）→ INTERNAL 脱敏。
func TestNilPrefsInternal(t *testing.T) {
	svc := NewService()
	ctx := context.Background()
	if _, err := svc.GetLayout(ctx, 1); !errors.Is(err, errcode.ErrInternal) {
		t.Fatalf("GetLayout: %v", err)
	}
	if _, err := svc.SetLayout(ctx, 1, []byte(`{}`)); !errors.Is(err, errcode.ErrInternal) {
		t.Fatalf("SetLayout: %v", err)
	}
}

func TestSetLayoutCustomCards(t *testing.T) {
	svc := newLayoutService()
	ctx := context.Background()
	body := layoutJSON(1,
		allCardsJSON+`,{"id":"n0123456789abcdef","hidden":false,"kind":"note","title":"值班备注","body":"先看磁盘"},`+
			`{"id":"ssites","hidden":false,"kind":"shortcut","target":"/sites"}`,
		allModulesJSON)
	saved, err := svc.SetLayout(ctx, 3, []byte(body))
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	if len(saved.Cards) != 6 || saved.Cards[4].Kind != "note" || saved.Cards[4].Title != "值班备注" ||
		saved.Cards[5].Kind != "shortcut" || saved.Cards[5].Target != "/sites" {
		t.Fatalf("自定义卡未按顺序保留: %+v", saved.Cards)
	}
	again, err := svc.GetLayout(ctx, 3)
	if err != nil || len(again.Cards) != 6 || again.Cards[4].Body != "先看磁盘" {
		t.Fatalf("读回: %+v %v", again, err)
	}

	rejects := []string{
		layoutJSON(1, allCardsJSON+`,{"id":"n0123456789abcdef","hidden":false,"kind":"note","title":"","body":""}`, allModulesJSON),
		layoutJSON(1, allCardsJSON+`,{"id":"ssites","hidden":false,"kind":"shortcut","target":"/nope"}`, allModulesJSON),
		layoutJSON(1, allCardsJSON+`,{"id":"ssites","hidden":false,"kind":"shortcut","target":"/sites"},{"id":"ssites","hidden":false,"kind":"shortcut","target":"/sites"}`, allModulesJSON),
	}
	for i, b := range rejects {
		if _, err := svc.SetLayout(ctx, 4, []byte(b)); err == nil || codeOf(err) != "AUTH_012" {
			t.Fatalf("case %d 应拒绝: %v", i, err)
		}
	}
}

func codeOf(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		return ec.Symbol()
	}
	return err.Error()
}

func fieldsOf(err error) string {
	var ec *errcode.Error
	if errors.As(err, &ec) {
		if vd, ok := ec.Data().(errcode.ValidationData); ok {
			b, _ := json.Marshal(vd)
			return string(b)
		}
		return fmt.Sprint(ec.Data())
	}
	return ""
}
