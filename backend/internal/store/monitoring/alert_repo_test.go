package monitoring

import (
	"context"
	"strings"
	"testing"
)

func TestAlertRuleRepoRoundTrip(t *testing.T) {
	db := newPrefDB(t)
	repo := NewAlertRepo(db)
	ctx := context.Background()

	rows, err := repo.ListAlertRules(ctx)
	if err != nil {
		t.Fatalf("list empty: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("new db rules = %d", len(rows))
	}

	created, err := repo.InsertAlertRule(ctx, "cpu", 90, 5, true)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	if created.ID <= 0 || !created.Enabled || created.Metric != "cpu" || created.DurationMin != 5 {
		t.Fatalf("created = %+v", created)
	}
	load, err := repo.InsertAlertRule(ctx, "load", 1.5, 1, false)
	if err != nil {
		t.Fatalf("insert load: %v", err)
	}
	rows, err = repo.ListAlertRules(ctx)
	if err != nil || len(rows) != 2 {
		t.Fatalf("list = %+v err %v", rows, err)
	}
	if rows[0].ID != created.ID || rows[1].ID != load.ID || rows[1].Enabled || rows[1].Threshold != 1.5 {
		t.Fatalf("order/values = %+v", rows)
	}

	if err := repo.UpdateAlertRule(ctx, created.ID, "mem", 80, 10, false); err != nil {
		t.Fatalf("update: %v", err)
	}
	rows, err = repo.ListAlertRules(ctx)
	if err != nil || rows[0].Metric != "mem" || rows[0].Threshold != 80 || rows[0].DurationMin != 10 || rows[0].Enabled {
		t.Fatalf("updated = %+v err %v", rows, err)
	}
	if err := repo.DeleteAlertRule(ctx, load.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := repo.DeleteAlertRule(ctx, load.ID); err != ErrAlertRuleNotFound {
		t.Fatalf("second delete = %v", err)
	}
	if err := repo.UpdateAlertRule(ctx, 999, "cpu", 1, 1, true); err != ErrAlertRuleNotFound {
		t.Fatalf("missing update = %v", err)
	}
	rows, err = repo.ListAlertRules(ctx)
	if err != nil || len(rows) != 1 || rows[0].ID != created.ID {
		t.Fatalf("after delete = %+v err %v", rows, err)
	}
}

func TestAlertRuleCheckConstraint(t *testing.T) {
	db := newPrefDB(t)
	_, err := db.Exec(`INSERT INTO monitoring_alert_rule
		(metric, threshold, duration_minutes, enabled, created_at, updated_at)
		VALUES ('net', 10, 1, 1, '2026-12-16T00:00:00Z', '2026-12-16T00:00:00Z')`)
	if err == nil || !strings.Contains(err.Error(), "CHECK") && !strings.Contains(err.Error(), "constraint") {
		t.Fatalf("bad metric should be rejected, err=%v", err)
	}
	_, err = db.Exec(`INSERT INTO monitoring_alert_rule
		(metric, threshold, duration_minutes, enabled, created_at, updated_at)
		VALUES ('cpu', 101, 1, 1, '2026-12-16T00:00:00Z', '2026-12-16T00:00:00Z')`)
	if err == nil {
		t.Fatal("cpu threshold 101 should be rejected")
	}
}
