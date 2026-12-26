package monitoring

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	storemon "github.com/dougong/dougong/backend/internal/store/monitoring"
)

type memRules struct {
	rows []storemon.AlertRule
	next int64
}

func (m *memRules) ListAlertRules(context.Context) ([]storemon.AlertRule, error) {
	out := make([]storemon.AlertRule, len(m.rows))
	copy(out, m.rows)
	return out, nil
}

func (m *memRules) InsertAlertRule(_ context.Context, metric string, threshold float64, minutes int, enabled bool) (storemon.AlertRule, error) {
	m.next++
	row := storemon.AlertRule{
		ID: m.next, Metric: metric, Threshold: threshold, DurationMin: minutes, Enabled: enabled,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	m.rows = append(m.rows, row)
	return row, nil
}

func (m *memRules) UpdateAlertRule(_ context.Context, id int64, metric string, threshold float64, minutes int, enabled bool) error {
	for i := range m.rows {
		if m.rows[i].ID == id {
			m.rows[i].Metric = metric
			m.rows[i].Threshold = threshold
			m.rows[i].DurationMin = minutes
			m.rows[i].Enabled = enabled
			m.rows[i].UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return storemon.ErrAlertRuleNotFound
}

func (m *memRules) DeleteAlertRule(_ context.Context, id int64) error {
	for i := range m.rows {
		if m.rows[i].ID == id {
			m.rows = append(m.rows[:i], m.rows[i+1:]...)
			return nil
		}
	}
	return storemon.ErrAlertRuleNotFound
}

type memAudit struct{ entries []audit.Entry }

func (m *memAudit) Record(_ context.Context, e audit.Entry) error {
	m.entries = append(m.entries, e)
	return nil
}

func f64p(v float64) *float64 { return &v }

func cpuAt(ts time.Time, v float64) Sample { return Sample{TS: ts, CPUTotal: f64p(v)} }

func ruleBody(metric string, threshold float64, minutes float64, enabled bool) AlertRuleBody {
	return AlertRuleBody{Metric: metric, Threshold: &threshold, DurationMinutes: &minutes, Enabled: &enabled}
}

func TestAlertFiresAfterDurationAndResolves(t *testing.T) {
	svc := NewService()
	rules := &memRules{}
	aud := &memAudit{}
	svc.rules = rules
	svc.audit = aud
	actor := &authsvc.Identity{UserID: 1, Username: "admin", Role: authsvc.RoleAdmin}
	ctx := context.Background()
	minutes := 5.0
	body := ruleBody("cpu", 90, minutes, true)
	created, err := svc.CreateAlertRule(ctx, actor, body)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	base := time.Date(2026, 12, 16, 1, 0, 0, 0, time.UTC)
	svc.EvaluateAlerts(ctx, cpuAt(base, 95))
	svc.EvaluateAlerts(ctx, cpuAt(base.Add(4*time.Minute), 95))
	if n := len(svc.Alerts().Active); n != 0 {
		t.Fatalf("active before duration = %d", n)
	}
	svc.EvaluateAlerts(ctx, cpuAt(base.Add(5*time.Minute), 95))
	got := svc.Alerts()
	if len(got.Active) != 1 || got.Active[0].RuleID != created.ID {
		t.Fatalf("active = %+v", got.Active)
	}
	if got.Active[0].Message == "" || !strings.Contains(got.Active[0].Message, "CPU 使用率") {
		t.Fatalf("message = %q", got.Active[0].Message)
	}
	svc.EvaluateAlerts(ctx, cpuAt(base.Add(6*time.Minute), 10))
	got = svc.Alerts()
	if len(got.Active) != 0 {
		t.Fatalf("should resolve, active=%+v", got.Active)
	}
	if len(got.Events) != 2 || got.Events[0].Kind != eventClose || got.Events[1].Kind != eventOpen {
		t.Fatalf("events = %+v", got.Events)
	}
}

func TestAlertMissingSampleDoesNotReset(t *testing.T) {
	eng := newAlertEngine()
	rule := storemon.AlertRule{ID: 1, Metric: "cpu", Threshold: 90, DurationMin: 5, Enabled: true}
	base := time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)
	eng.apply(cpuAt(base, 95), []storemon.AlertRule{rule})
	eng.apply(Sample{TS: base.Add(4 * time.Minute)}, []storemon.AlertRule{rule})
	eng.apply(cpuAt(base.Add(5*time.Minute), 91), []storemon.AlertRule{rule})
	if len(eng.snapshot().Active) != 1 {
		t.Fatal("missing sample should keep the breach clock")
	}
}

func TestAlertDropResetsClock(t *testing.T) {
	eng := newAlertEngine()
	rule := storemon.AlertRule{ID: 1, Metric: "cpu", Threshold: 90, DurationMin: 5, Enabled: true}
	base := time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC)
	eng.apply(cpuAt(base, 95), []storemon.AlertRule{rule})
	eng.apply(cpuAt(base.Add(4*time.Minute), 10), []storemon.AlertRule{rule})
	eng.apply(cpuAt(base.Add(4*time.Minute+time.Second), 95), []storemon.AlertRule{rule})
	eng.apply(cpuAt(base.Add(8*time.Minute), 95), []storemon.AlertRule{rule})
	if len(eng.snapshot().Active) != 0 {
		t.Fatal("new streak is only 4 minutes")
	}
	eng.apply(cpuAt(base.Add(9*time.Minute+time.Second), 95), []storemon.AlertRule{rule})
	if len(eng.snapshot().Active) != 1 {
		t.Fatal("5 minutes of the new streak should fire")
	}
}

func TestAlertDiskPeakAndLoadRaw(t *testing.T) {
	eng := newAlertEngine()
	base := time.Date(2026, 12, 16, 4, 0, 0, 0, time.UTC)
	disk := storemon.AlertRule{ID: 2, Metric: "disk", Threshold: 70, DurationMin: 1, Enabled: true}
	load := storemon.AlertRule{ID: 3, Metric: "load", Threshold: 2, DurationMin: 1, Enabled: true}
	sample := Sample{
		TS: base,
		DiskCapacity: []DiskCapacityItem{
			{Mount: "/", TotalBytes: 100, UsedBytes: 10},
			{Mount: "/data", TotalBytes: 1000, UsedBytes: 800},
		},
		Load1: f64p(2.5),
	}
	eng.apply(sample, []storemon.AlertRule{disk, load})
	later := sample
	later.TS = base.Add(time.Minute)
	eng.apply(later, []storemon.AlertRule{disk, load})
	got := eng.snapshot()
	if len(got.Active) != 2 {
		t.Fatalf("active = %+v", got.Active)
	}
	var diskMsg, loadMsg string
	for _, a := range got.Active {
		if a.Metric == "disk" {
			diskMsg = a.Message
			if a.Mount != "/data" {
				t.Fatalf("disk mount = %q", a.Mount)
			}
		}
		if a.Metric == "load" {
			loadMsg = a.Message
		}
	}
	if !strings.Contains(diskMsg, "/data") || !strings.Contains(diskMsg, "%") {
		t.Fatalf("disk message = %q", diskMsg)
	}
	if !strings.Contains(loadMsg, "1 分钟负载") || strings.Contains(loadMsg, "%") {
		t.Fatalf("load message = %q", loadMsg)
	}
}

func TestAlertEventRingCapsAt200(t *testing.T) {
	eng := newAlertEngine()
	rule := storemon.AlertRule{ID: 8, Metric: "cpu", Threshold: 1, DurationMin: 1, Enabled: true}
	base := time.Date(2026, 12, 16, 5, 0, 0, 0, time.UTC)
	for i := 0; i < 120; i++ {
		start := base.Add(time.Duration(i) * 2 * time.Minute)
		eng.apply(cpuAt(start, 5), []storemon.AlertRule{rule})
		eng.apply(cpuAt(start.Add(time.Minute), 5), []storemon.AlertRule{rule})
		eng.apply(cpuAt(start.Add(time.Minute+time.Second), 0), []storemon.AlertRule{rule})
	}
	got := eng.snapshot()
	if len(got.Events) != alertEventCap {
		t.Fatalf("events = %d want %d", len(got.Events), alertEventCap)
	}
	if got.Events[0].ID != 240 || got.Events[len(got.Events)-1].ID != 41 {
		t.Fatalf("ring bounds newest=%d oldest=%d", got.Events[0].ID, got.Events[len(got.Events)-1].ID)
	}
}

func TestAlertRuleValidationAndAudit(t *testing.T) {
	svc := NewService()
	rules := &memRules{}
	aud := &memAudit{}
	svc.rules = rules
	svc.audit = aud
	actor := &authsvc.Identity{UserID: 3, Username: "admin"}
	ctx := context.Background()
	bad := ruleBody("net", 10, 1, true)
	_, err := svc.CreateAlertRule(ctx, actor, bad)
	wantSymbol(t, err, "AUTH_012")
	over := ruleBody("cpu", 101, 1, true)
	_, err = svc.CreateAlertRule(ctx, actor, over)
	wantSymbol(t, err, "AUTH_012")
	frac := ruleBody("mem", 50, 1.5, true)
	_, err = svc.CreateAlertRule(ctx, actor, frac)
	wantSymbol(t, err, "AUTH_012")
	ok, err := svc.CreateAlertRule(ctx, actor, ruleBody("mem", 80, 2, true))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(aud.entries) != 1 || aud.entries[0].Action != auditActionRuleCreate || aud.entries[0].Result != audit.ResultSuccess {
		t.Fatalf("audit = %+v", aud.entries)
	}
	err = svc.DeleteAlertRule(ctx, actor, ok.ID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	err = svc.DeleteAlertRule(ctx, actor, ok.ID)
	wantSymbol(t, err, "MON_005")
	for i := 0; i < maxAlertRules; i++ {
		if _, err := svc.CreateAlertRule(ctx, actor, ruleBody("load", 1, 1, false)); err != nil {
			t.Fatalf("fill %d: %v", i, err)
		}
	}
	_, err = svc.CreateAlertRule(ctx, actor, ruleBody("load", 1, 1, false))
	wantSymbol(t, err, "MON_008")
}

func TestCollectorTickEvaluatesAlerts(t *testing.T) {
	svc := NewService()
	counter := &listCounter{}
	svc.rules = counter
	col := NewCollector(svc)
	col.tick(context.Background())
	if counter.n != 1 {
		t.Fatalf("tick list calls = %d", counter.n)
	}
	if _, ok := svc.Buffer().Latest(); !ok {
		t.Fatal("tick should still publish the sample")
	}
	counter.err = errors.New("db down")
	col.tick(context.Background())
	if counter.n != 2 {
		t.Fatalf("second tick list calls = %d", counter.n)
	}
}

type listCounter struct {
	n   int
	err error
}

func (c *listCounter) ListAlertRules(context.Context) ([]storemon.AlertRule, error) {
	c.n++
	if c.err != nil {
		return nil, c.err
	}
	return nil, nil
}

func (c *listCounter) InsertAlertRule(context.Context, string, float64, int, bool) (storemon.AlertRule, error) {
	return storemon.AlertRule{}, nil
}

func (c *listCounter) UpdateAlertRule(context.Context, int64, string, float64, int, bool) error {
	return nil
}

func (c *listCounter) DeleteAlertRule(context.Context, int64) error { return nil }
