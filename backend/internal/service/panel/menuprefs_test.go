package panel

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storeauth "github.com/dougong/dougong/backend/internal/store/auth"
)

// newMenuPrefsService 构造带固定菜单登记表的服务（v3.11 菜单显示偏好测试）：
// panel-settings（保护项）、panel-about、user-security 分组（users 两角色可见 /
// roles 仅 admin）、monitoring（monitoring.view）。
func newMenuPrefsService(t *testing.T, prefs PrefStore) *Service {
	t.Helper()
	svc := New(nil, WithPrefStore(prefs))
	svc.Menus().Register(
		MenuItem{Key: "panel-settings", Permission: "panel.view", Title: "面板设置", Path: "/settings",
			Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
		MenuItem{Key: "panel-about", Permission: "panel.view", Title: "关于", Path: "/about",
			Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
		MenuItem{Key: "user-security", Title: "用户与安全", Path: "",
			Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly},
			Children: []MenuItem{
				{Key: "users", Permission: authsvc.PermAccountUserView, Title: "用户管理", Path: "/users",
					Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
				{Key: "roles", Permission: authsvc.PermAccountRoleManage, Title: "角色管理", Path: "/roles",
					Visibility: []string{storeauth.RoleAdmin}},
			}},
		MenuItem{Key: "monitoring", Permission: authsvc.PermMonitoringView, Title: "监控概览", Path: "/monitoring",
			Visibility: []string{storeauth.RoleAdmin, storeauth.RoleReadonly}},
	)
	return svc
}

func adminIdentity(userID int64) *authsvc.Identity {
	return &authsvc.Identity{UserID: userID, Role: storeauth.RoleAdmin}
}

func readonlyIdentity(userID int64) *authsvc.Identity {
	return &authsvc.Identity{UserID: userID, Role: storeauth.RoleReadonly, Permissions: authsvc.ReadonlyPermissions()}
}

func customIdentity(userID int64, perms ...string) *authsvc.Identity {
	return &authsvc.Identity{UserID: userID, Role: "custom-1", Permissions: perms}
}

type faultPrefs struct {
	base   *memPrefs
	getErr error
	putErr error
}

func (f *faultPrefs) GetPref(ctx context.Context, userID int64, key string) (string, bool, error) {
	if f.getErr != nil {
		return "", false, f.getErr
	}
	return f.base.GetPref(ctx, userID, key)
}

func (f *faultPrefs) PutPref(ctx context.Context, userID int64, key, value string) error {
	if f.putErr != nil {
		return f.putErr
	}
	return f.base.PutPref(ctx, userID, key, value)
}

func TestMenuPrefsDefaultsAndStoredCleaning(t *testing.T) {
	tests := []struct {
		name         string
		stored       string
		hasStored    bool
		wantHidden   []string
		wantExplicit bool
	}{
		{name: "no record", hasStored: false, wantHidden: []string{}, wantExplicit: false},
		{name: "empty array", stored: "[]", hasStored: true, wantHidden: []string{}, wantExplicit: true},
		{name: "valid sorted", stored: `["monitoring","users"]`, hasStored: true,
			wantHidden: []string{"monitoring", "users"}, wantExplicit: true},
		{name: "duplicate and unsorted", stored: `["users","monitoring","users"]`, hasStored: true,
			wantHidden: []string{"monitoring", "users"}, wantExplicit: true},
		{name: "clean unknown protected and keep invisible", stored: `["roles","panel-settings","ghost","monitoring"]`,
			hasStored: true, wantHidden: []string{"monitoring", "roles"}, wantExplicit: true},
		{name: "only protected -> explicit true", stored: `["panel-settings"]`, hasStored: true,
			wantHidden: []string{}, wantExplicit: true},
		{name: "corrupt json", stored: "not-json", hasStored: true, wantHidden: []string{}, wantExplicit: false},
		{name: "json null", stored: "null", hasStored: true, wantHidden: []string{}, wantExplicit: false},
		{name: "json object", stored: "{}", hasStored: true, wantHidden: []string{}, wantExplicit: false},
		{name: "json string", stored: `"monitoring"`, hasStored: true, wantHidden: []string{}, wantExplicit: false},
		{name: "number array", stored: "[1,2]", hasStored: true, wantHidden: []string{}, wantExplicit: false},
		{name: "mixed array", stored: `["monitoring",1]`, hasStored: true, wantHidden: []string{}, wantExplicit: false},
		{name: "null element", stored: `[null]`, hasStored: true, wantHidden: []string{}, wantExplicit: false},
		{name: "empty stored", stored: "", hasStored: true, wantHidden: []string{}, wantExplicit: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs := newMemPrefs()
			if tt.hasStored {
				prefs.values[prefs.key(2, MenuPrefsKey)] = tt.stored
			}
			svc := newMenuPrefsService(t, prefs)
			view, err := svc.MenuPrefs(context.Background(), readonlyIdentity(2))
			if err != nil {
				t.Fatalf("MenuPrefs: %v", err)
			}
			if !reflect.DeepEqual(view.Hidden, tt.wantHidden) || view.Explicit != tt.wantExplicit {
				t.Fatalf("view = %+v, want hidden=%v explicit=%v", view, tt.wantHidden, tt.wantExplicit)
			}
			if view.Hidden == nil {
				t.Fatal("hidden must be non-nil slice (JSON [] not null)")
			}
		})
	}
}

func TestMenuPrefsPrefsUnavailable(t *testing.T) {
	svc := newMenuPrefsService(t, nil)
	ctx := context.Background()
	view, err := svc.MenuPrefs(ctx, adminIdentity(1))
	if err != nil || view.Explicit || len(view.Hidden) != 0 {
		t.Fatalf("no prefs read = %+v err=%v", view, err)
	}
	_, err = svc.UpdateMenuPrefs(ctx, adminIdentity(1), UpdateMenuPrefsRequest{Hidden: []string{"monitoring"}})
	wantSymbol(t, err, "INTERNAL")
}

func TestMenuPrefsReadWriteErrors(t *testing.T) {
	ctx := context.Background()
	id := adminIdentity(1)

	prefs := &faultPrefs{base: newMemPrefs(), getErr: errors.New("db down")}
	svc := newMenuPrefsService(t, prefs)
	_, err := svc.MenuPrefs(ctx, id)
	wantSymbol(t, err, "INTERNAL")
	_, err = svc.UpdateMenuPrefs(ctx, id, UpdateMenuPrefsRequest{Hidden: []string{"monitoring"}})
	wantSymbol(t, err, "INTERNAL")
	_, err = svc.UpdateMenuPrefs(ctx, id, UpdateMenuPrefsRequest{ClearAll: true})
	wantSymbol(t, err, "INTERNAL")

	prefs2 := &faultPrefs{base: newMemPrefs()}
	prefs2.base.values[prefs2.base.key(1, MenuPrefsKey)] = `["users"]`
	prefs2.putErr = errors.New("disk full")
	svc2 := newMenuPrefsService(t, prefs2)
	_, err = svc2.UpdateMenuPrefs(ctx, id, UpdateMenuPrefsRequest{Hidden: []string{"monitoring"}})
	wantSymbol(t, err, "INTERNAL")
	if got := prefs2.base.values[prefs2.base.key(1, MenuPrefsKey)]; got != `["users"]` {
		t.Fatalf("original pref mutated on write failure: %s", got)
	}

	// nil 身份防御（正常链路由 AuthRequired 拦截）：AUTH_001。
	_, err = svc2.MenuPrefs(ctx, nil)
	wantSymbol(t, err, "AUTH_001")
	_, err = svc2.UpdateMenuPrefs(ctx, nil, UpdateMenuPrefsRequest{Hidden: []string{}})
	wantSymbol(t, err, "AUTH_001")
}

func TestMenuPrefsUpdateValidation(t *testing.T) {
	tests := []struct {
		name       string
		identity   *authsvc.Identity
		req        UpdateMenuPrefsRequest
		wantErr    bool
		wantField  string
		wantHidden []string
	}{
		{name: "admin hide leaf", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{"monitoring"}}, wantHidden: []string{"monitoring"}},
		{name: "admin hide group", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{"user-security"}}, wantHidden: []string{"user-security"}},
		{name: "admin hide children sorted", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{"users", "roles"}}, wantHidden: []string{"roles", "users"}},
		{name: "admin hide panel-settings", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{"panel-settings"}}, wantErr: true, wantField: "hidden"},
		{name: "admin hide unknown", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{"ghost"}}, wantErr: true, wantField: "hidden"},
		{name: "admin hide empty key", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{""}}, wantErr: true, wantField: "hidden"},
		{name: "readonly hide visible leaf", identity: readonlyIdentity(2),
			req: UpdateMenuPrefsRequest{Hidden: []string{"users"}}, wantHidden: []string{"users"}},
		{name: "readonly hide visible group", identity: readonlyIdentity(2),
			req: UpdateMenuPrefsRequest{Hidden: []string{"user-security"}}, wantHidden: []string{"user-security"}},
		{name: "readonly hide invisible admin item", identity: readonlyIdentity(2),
			req: UpdateMenuPrefsRequest{Hidden: []string{"roles"}}, wantErr: true, wantField: "hidden"},
		{name: "custom hide permitted item", identity: customIdentity(3, authsvc.PermMonitoringView),
			req: UpdateMenuPrefsRequest{Hidden: []string{"monitoring"}}, wantHidden: []string{"monitoring"}},
		{name: "custom hide unauthorized item", identity: customIdentity(3, authsvc.PermMonitoringView),
			req: UpdateMenuPrefsRequest{Hidden: []string{"users"}}, wantErr: true, wantField: "hidden"},
		{name: "duplicates deduped", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{"monitoring", "monitoring"}}, wantHidden: []string{"monitoring"}},
		{name: "clearAll with empty list", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{}, ClearAll: true}, wantHidden: []string{}},
		{name: "clearAll with nil list", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{ClearAll: true}, wantHidden: []string{}},
		{name: "clearAll with non-empty list", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: []string{"monitoring"}, ClearAll: true}, wantErr: true, wantField: "hidden"},
		{name: "normal save with nil list", identity: adminIdentity(1),
			req: UpdateMenuPrefsRequest{Hidden: nil}, wantErr: true, wantField: "hidden"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs := newMemPrefs()
			svc := newMenuPrefsService(t, prefs)
			view, err := svc.UpdateMenuPrefs(context.Background(), tt.identity, tt.req)
			if tt.wantErr {
				fields := validationFields(t, err)
				if len(fields) == 0 || fields[0].Field != tt.wantField {
					t.Fatalf("fields = %+v, want field=%s", fields, tt.wantField)
				}
				if len(prefs.values) != 0 {
					t.Fatalf("invalid update must not write prefs: %v", prefs.values)
				}
				return
			}
			if err != nil {
				t.Fatalf("UpdateMenuPrefs: %v", err)
			}
			if !reflect.DeepEqual(view.Hidden, tt.wantHidden) || !view.Explicit {
				t.Fatalf("view = %+v, want hidden=%v explicit=true", view, tt.wantHidden)
			}
			if view.Hidden == nil {
				t.Fatal("hidden must be non-nil slice")
			}
		})
	}
}

func TestMenuPrefsValueMaxBytes(t *testing.T) {
	prefs := newMemPrefs()
	svc := newMenuPrefsService(t, prefs)
	hugeKey := strings.Repeat("k", MenuPrefsValueMaxBytes)
	svc.Menus().Register(MenuItem{Key: hugeKey, Title: "超大项", Path: "/huge",
		Visibility: []string{storeauth.RoleAdmin}})

	_, err := svc.UpdateMenuPrefs(context.Background(), adminIdentity(1),
		UpdateMenuPrefsRequest{Hidden: []string{hugeKey}})
	fields := validationFields(t, err)
	if len(fields) == 0 || fields[0].Field != "hidden" {
		t.Fatalf("fields = %+v, want field=hidden", fields)
	}
	if len(prefs.values) != 0 {
		t.Fatalf("oversized value must not be written: %v", prefs.values)
	}
}

func TestMenuPrefsMergeAndIsolation(t *testing.T) {
	ctx := context.Background()
	prefs := newMemPrefs()
	// readonly 账号 2 的旧偏好：roles 已登记但当前不可见（保留），monitoring 可见，
	// ghost 未登记与 panel-settings 保护项在读取清洗时丢弃。
	prefs.values[prefs.key(2, MenuPrefsKey)] = `["monitoring","roles","ghost","panel-settings"]`
	svc := newMenuPrefsService(t, prefs)
	ro := readonlyIdentity(2)
	admin := adminIdentity(1)

	// 普通保存：提交 users + monitoring，保留暂不可见的 roles；结果去重 + 字典序。
	view, err := svc.UpdateMenuPrefs(ctx, ro, UpdateMenuPrefsRequest{Hidden: []string{"users", "monitoring"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(view.Hidden, []string{"monitoring", "roles", "users"}) || !view.Explicit {
		t.Fatalf("merged view = %+v", view)
	}
	var stored []string
	if err := json.Unmarshal([]byte(prefs.values[prefs.key(2, MenuPrefsKey)]), &stored); err != nil {
		t.Fatalf("stored not json array: %v", err)
	}
	if !reflect.DeepEqual(stored, []string{"monitoring", "roles", "users"}) {
		t.Fatalf("stored = %v", stored)
	}

	// 取消隐藏可见项 monitoring（未提交即移除）；保留项 roles 仍在。
	view, err = svc.UpdateMenuPrefs(ctx, ro, UpdateMenuPrefsRequest{Hidden: []string{"users"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(view.Hidden, []string{"roles", "users"}) {
		t.Fatalf("after unhide monitoring = %+v", view)
	}

	// 账号隔离：账号 1（admin）读默认空；写入不影响账号 2。
	adminView, err := svc.MenuPrefs(ctx, admin)
	if err != nil || adminView.Explicit || len(adminView.Hidden) != 0 {
		t.Fatalf("admin default = %+v err=%v", adminView, err)
	}
	if _, err := svc.UpdateMenuPrefs(ctx, admin, UpdateMenuPrefsRequest{Hidden: []string{"panel-about"}}); err != nil {
		t.Fatal(err)
	}
	roView, err := svc.MenuPrefs(ctx, ro)
	if err != nil || !reflect.DeepEqual(roView.Hidden, []string{"roles", "users"}) {
		t.Fatalf("readonly view changed by admin = %+v err=%v", roView, err)
	}

	// 显示全部（clearAll）：清空含暂不可见保留项 roles；响应与后续读取均为 []。
	cleared, err := svc.UpdateMenuPrefs(ctx, ro, UpdateMenuPrefsRequest{ClearAll: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cleared.Hidden, []string{}) || !cleared.Explicit {
		t.Fatalf("clearAll view = %+v", cleared)
	}
	after, err := svc.MenuPrefs(ctx, ro)
	if err != nil || !reflect.DeepEqual(after.Hidden, []string{}) || !after.Explicit {
		t.Fatalf("after clearAll = %+v err=%v", after, err)
	}
	if got := prefs.values[prefs.key(2, MenuPrefsKey)]; got != "[]" {
		t.Fatalf("stored after clearAll = %q, want []", got)
	}
}

// TestMenuPrefsStoredExplicitAfterFullClean 验证合法数组全部被清洗后仍 explicit=true。
func TestMenuPrefsStoredExplicitAfterFullClean(t *testing.T) {
	prefs := newMemPrefs()
	prefs.values[prefs.key(1, MenuPrefsKey)] = `["panel-settings","ghost"]`
	svc := newMenuPrefsService(t, prefs)
	view, err := svc.MenuPrefs(context.Background(), adminIdentity(1))
	if err != nil {
		t.Fatal(err)
	}
	if !view.Explicit || len(view.Hidden) != 0 || view.Hidden == nil {
		t.Fatalf("view = %+v, want explicit=true hidden=[]", view)
	}
}

// TestMenuPrefsInvalidKeyMessage 锁定 AUTH_012 面向用户的字段文案（ER-04）。
func TestMenuPrefsInvalidKeyMessage(t *testing.T) {
	svc := newMenuPrefsService(t, newMemPrefs())
	_, err := svc.UpdateMenuPrefs(context.Background(), adminIdentity(1),
		UpdateMenuPrefsRequest{Hidden: []string{"panel-settings"}})
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("want errcode, got %v", err)
	}
	vd, ok := ec.Data().(errcode.ValidationData)
	if !ok || len(vd.Fields) != 1 || vd.Fields[0].Message != "不能隐藏面板设置或无权访问的菜单项" ||
		vd.Fields[0].MessageEn != "Cannot hide panel settings or a menu item you cannot access" {
		t.Fatalf("fields = %+v", ec.Data())
	}
}
