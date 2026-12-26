package monitoring

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
)

type fakeSignal struct {
	calls []string
	err   error
}

func (f *fakeSignal) Signal(_ context.Context, pid int32, kind string) error {
	f.calls = append(f.calls, itoa(int64(pid))+":"+kind)
	return f.err
}

func TestSignalRejectsProtectedPIDWithoutCallingProcess(t *testing.T) {
	svc := NewService()
	fake := &fakeSignal{}
	aud := &memAudit{}
	svc.SetProcessSignaler(fake)
	svc.audit = aud
	actor := &authsvc.Identity{UserID: 1, Username: "admin"}
	ctx := context.Background()

	one := int64(1)
	_, err := svc.SignalProcess(ctx, actor, SignalBody{PID: &one, Signal: signalTerm})
	wantSymbol(t, err, "MON_006")

	self := int64(os.Getpid())
	_, err = svc.SignalProcess(ctx, actor, SignalBody{PID: &self, Signal: signalKill})
	wantSymbol(t, err, "MON_006")

	zero := int64(0)
	_, err = svc.SignalProcess(ctx, actor, SignalBody{PID: &zero, Signal: signalTerm})
	wantSymbol(t, err, "MON_006")

	if len(fake.calls) != 0 {
		t.Fatalf("signaler called: %v", fake.calls)
	}
	if len(aud.entries) != 3 {
		t.Fatalf("rejected attempts should be audited, got %d", len(aud.entries))
	}
	for _, e := range aud.entries {
		if e.Action != auditActionSignal || e.Result != audit.ResultFailure || e.ObjectType != auditObjectProcess {
			t.Fatalf("audit entry = %+v", e)
		}
	}
}

func TestSignalUsesFakeProcess(t *testing.T) {
	svc := NewService()
	fake := &fakeSignal{}
	aud := &memAudit{}
	svc.SetProcessSignaler(fake)
	svc.audit = aud
	actor := &authsvc.Identity{UserID: 4, Username: "admin"}
	ctx := context.Background()
	pid := int64(424242)

	got, err := svc.SignalProcess(ctx, actor, SignalBody{PID: &pid, Signal: signalTerm})
	if err != nil || got.PID != 424242 || got.Signal != signalTerm {
		t.Fatalf("term = %+v err %v", got, err)
	}
	got, err = svc.SignalProcess(ctx, actor, SignalBody{PID: &pid, Signal: signalKill})
	if err != nil || got.Signal != signalKill {
		t.Fatalf("kill = %+v err %v", got, err)
	}
	if len(fake.calls) != 2 || fake.calls[0] != "424242:term" || fake.calls[1] != "424242:kill" {
		t.Fatalf("calls = %v", fake.calls)
	}
	if aud.entries[0].Result != audit.ResultSuccess || aud.entries[1].Result != audit.ResultSuccess {
		t.Fatalf("audit = %+v", aud.entries)
	}

	fake.err = errors.New("gone")
	_, err = svc.SignalProcess(ctx, actor, SignalBody{PID: &pid, Signal: signalKill})
	wantSymbol(t, err, "MON_007")
	if aud.entries[len(aud.entries)-1].Result != audit.ResultFailure {
		t.Fatal("failed signal should audit failure")
	}

	_, err = svc.SignalProcess(ctx, actor, SignalBody{PID: &pid, Signal: "hup"})
	wantSymbol(t, err, "AUTH_012")
}
