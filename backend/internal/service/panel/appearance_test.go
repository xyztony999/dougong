package panel

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/dougong/dougong/backend/internal/errcode"
)

// memPrefs 是按键隔离的内存用户偏好替身（user_pref 表语义：user_id + pref_key）。
type memPrefs struct {
	values map[string]string
}

func newMemPrefs() *memPrefs { return &memPrefs{values: map[string]string{}} }

func (m *memPrefs) key(userID int64, key string) string {
	return fmt.Sprintf("%d/%s", userID, key)
}

func (m *memPrefs) GetPref(_ context.Context, userID int64, key string) (string, bool, error) {
	v, ok := m.values[m.key(userID, key)]
	return v, ok, nil
}

func (m *memPrefs) PutPref(_ context.Context, userID int64, key, value string) error {
	m.values[m.key(userID, key)] = value
	return nil
}

func validationFields(t *testing.T, err error) []errcode.FieldError {
	t.Helper()
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("want errcode, got %v", err)
	}
	if ec.Symbol() != "AUTH_012" {
		t.Fatalf("symbol = %s, want AUTH_012", ec.Symbol())
	}
	vd, ok := ec.Data().(errcode.ValidationData)
	if !ok {
		t.Fatalf("data type = %T, want ValidationData", ec.Data())
	}
	return vd.Fields
}

func TestAppearanceDefaultsAndSave(t *testing.T) {
	prefs := newMemPrefs()
	svc := New(nil, WithPrefStore(prefs))
	ctx := context.Background()
	view, err := svc.Appearance(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if view.Theme != ThemeSystem || view.Explicit || view.Palette != PaletteIndigo || view.PaletteExplicit {
		t.Fatalf("default = %+v, want system/indigo explicit=false", view)
	}

	// 只改明暗：配色保持默认。
	theme := ThemeLight
	saved, err := svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{Theme: &theme})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Theme != ThemeLight || !saved.Explicit || saved.Palette != PaletteIndigo || saved.PaletteExplicit {
		t.Fatalf("after theme only = %+v", saved)
	}

	// 只改配色：明暗及其 explicit 保持。
	palette := PaletteBright
	saved, err = svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{Palette: &palette})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Theme != ThemeLight || !saved.Explicit || saved.Palette != PaletteBright || !saved.PaletteExplicit {
		t.Fatalf("after palette only = %+v", saved)
	}

	again, err := svc.Appearance(ctx, 1)
	if err != nil || *again != *saved {
		t.Fatalf("read back = %+v err=%v, want %+v", again, err, saved)
	}
	// 账号之间互不影响。
	other, err := svc.Appearance(ctx, 2)
	if err != nil || other.Theme != ThemeSystem || other.Explicit || other.Palette != PaletteIndigo || other.PaletteExplicit {
		t.Fatalf("other user = %+v err=%v", other, err)
	}

	// v2.4 新增主题（松林/暮色/墨纸）与既有木构均可保存并回读。
	for _, p := range []string{PaletteWood, PaletteForest, PaletteDusk, PaletteInk} {
		want := p
		got, err := svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{Palette: &want})
		if err != nil {
			t.Fatalf("save palette %s: %v", p, err)
		}
		if got.Palette != want || !got.PaletteExplicit {
			t.Fatalf("save palette %s = %+v", p, got)
		}
	}
}

func TestAppearanceValidation(t *testing.T) {
	prefs := newMemPrefs()
	svc := New(nil, WithPrefStore(prefs))
	ctx := context.Background()

	bad := "blue"
	_, err := svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{Theme: &bad})
	fields := validationFields(t, err)
	if len(fields) != 1 || fields[0].Field != "theme" || fields[0].Message != "只能选择跟随系统、浅色或深色" ||
		fields[0].MessageEn != "Must be system, light or dark" {
		t.Fatalf("theme fields = %+v", fields)
	}

	badPalette := "neon"
	_, err = svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{Palette: &badPalette})
	fields = validationFields(t, err)
	if len(fields) != 1 || fields[0].Field != "palette" || fields[0].Message != "只能选择木构、靛蓝、明亮、松林、暮色或墨纸主题" ||
		fields[0].MessageEn != "Must be wood, indigo, bright, forest, dusk or ink" {
		t.Fatalf("palette fields = %+v", fields)
	}

	// theme 与 palette 同时非法 → 两项都报（逐项校验）。
	_, err = svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{Theme: &bad, Palette: &badPalette})
	fields = validationFields(t, err)
	if len(fields) != 2 || fields[0].Field != "theme" || fields[1].Field != "palette" {
		t.Fatalf("both invalid fields = %+v", fields)
	}

	// 至少一项。
	_, err = svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{})
	fields = validationFields(t, err)
	if len(fields) != 1 || fields[0].Field != "body" {
		t.Fatalf("empty req fields = %+v", fields)
	}
	if len(prefs.values) != 0 {
		t.Fatalf("invalid updates must not write prefs: %v", prefs.values)
	}
}

func TestAppearanceStoredInvalidFallsBack(t *testing.T) {
	prefs := newMemPrefs()
	prefs.values[prefs.key(1, prefKeyTheme)] = "weird"
	prefs.values[prefs.key(1, prefKeyPalette)] = "weird"
	svc := New(nil, WithPrefStore(prefs))
	view, err := svc.Appearance(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if view.Theme != ThemeSystem || view.Explicit || view.Palette != PaletteIndigo || view.PaletteExplicit {
		t.Fatalf("corrupt stored prefs = %+v, want defaults explicit=false", view)
	}
}

func TestAppearancePrefsUnavailable(t *testing.T) {
	svc := New(nil)
	ctx := context.Background()
	view, err := svc.Appearance(ctx, 1)
	if err != nil || view.Theme != ThemeSystem || view.Palette != PaletteIndigo {
		t.Fatalf("no prefs read = %+v err=%v", view, err)
	}
	theme := ThemeDark
	_, err = svc.UpdateAppearance(ctx, 1, UpdateAppearanceRequest{Theme: &theme})
	wantSymbol(t, err, "INTERNAL")
}
