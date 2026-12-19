package store

import (
	"context"
	"testing"
)

func TestMigration031TrashCleanupDefaults(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var id, enabled, days int
	var updated string
	if err := db.QueryRowContext(ctx,
		`SELECT id, enabled, retain_days, updated_at FROM trash_cleanup WHERE id = 1`,
	).Scan(&id, &enabled, &days, &updated); err != nil {
		t.Fatalf("row: %v", err)
	}
	if id != 1 || enabled != 0 || days != 7 || updated == "" {
		t.Fatalf("defaults id=%d enabled=%d days=%d updated=%q", id, enabled, days, updated)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM trash_cleanup`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
}
