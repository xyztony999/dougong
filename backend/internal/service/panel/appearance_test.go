package panel

import (
	"context"
	"testing"
)

type memPrefs struct {
	v  string
	ok bool
}

func (m *memPrefs) GetPref(context.Context, int64, string) (string, bool, error) {
	return m.v, m.ok, nil
}

func (m *memPrefs) PutPref(_ context.Context, _ int64, _, value string) error {
	m.v = value
	m.ok = true
	return nil
}

func TestAppearanceDefaultAndSave(t *testing.T) {
	prefs := &memPrefs{}
	svc := New(nil, WithPrefStore(prefs))
	view, err := svc.Appearance(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if view.Theme != ThemeSystem || view.Explicit {
		t.Fatalf("default = %+v", view)
	}
	saved, err := svc.UpdateAppearance(context.Background(), 1, ThemeLight)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Theme != ThemeLight || !saved.Explicit {
		t.Fatalf("saved = %+v", saved)
	}
	again, err := svc.Appearance(context.Background(), 1)
	if err != nil || again.Theme != ThemeLight || !again.Explicit {
		t.Fatalf("read back = %+v %v", again, err)
	}
	if _, err := svc.UpdateAppearance(context.Background(), 1, "blue"); err == nil {
		t.Fatal("illegal theme accepted")
	}
}
