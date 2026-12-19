package dbpostgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestSocketEndpoint(t *testing.T) {
	dir, port := socketEndpoint("/var/run/postgresql/.s.PGSQL.5432")
	if dir != "/var/run/postgresql" || port != 5432 {
		t.Fatalf("got %s %d", dir, port)
	}
	dir, port = socketEndpoint(`/tmp/.s.PGSQL.5433`)
	if dir != "/tmp" || port != 5433 {
		t.Fatalf("custom port: %s %d", dir, port)
	}
	dir, port = socketEndpoint("/run/postgresql/custom.sock")
	if dir != "/run/postgresql" || port != 5432 {
		t.Fatalf("fallback port: %s %d", dir, port)
	}
}

func TestQuoteIdent(t *testing.T) {
	if got := quoteIdent("app_db"); got != `"app_db"` {
		t.Fatalf("quote = %s", got)
	}
	if got := quoteIdent(`a"b`); got != `"a""b"` {
		t.Fatalf("escaped = %s", got)
	}
}

func TestClassifyPG(t *testing.T) {
	err := classifyPG(&pgconn.PgError{Code: "28P01", Message: "password authentication failed"})
	if !errors.Is(err, ErrAuthRejected) {
		t.Fatalf("auth: %v", err)
	}
	err = classifyPG(&pgconn.PgError{Code: "42P04", Message: "already exists"})
	if !errors.Is(err, ErrDatabaseExists) {
		t.Fatalf("exists: %v", err)
	}
	err = classifyPG(&pgconn.PgError{Code: "42P01", Message: "missing"})
	if !errors.Is(err, ErrTableNotFound) {
		t.Fatalf("table: %v", err)
	}
	err = classifyPG(errors.New("dial tcp 127.0.0.1:5432: connect: connection refused"))
	if !errors.Is(err, ErrConnFailed) {
		t.Fatalf("conn: %v", err)
	}
}
