package auth

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"

	"github.com/google/uuid"
)

var ctx = context.Background()

// testStore abre um banco isolado e devolve as queries, o pool e uma conta.
func testStore(t *testing.T) (*db.Queries, *sql.DB, uuid.UUID) {
	t.Helper()
	sqlDB, err := db.Open(ctx, dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	q := db.New(sqlDB)
	row, err := q.CreateLearner(ctx, db.CreateLearnerParams{Email: "ana@example.com", PasswordHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return q, sqlDB, row.ID
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

// testSQL é o pool do último newSessions, para consultas diretas nos testes.
var testSQL *sql.DB

func newSessions(t *testing.T) (*DBSessions, *fakeClock, *db.Queries, uuid.UUID) {
	q, sqlDB, id := testStore(t)
	testSQL = sqlDB
	clock := &fakeClock{now: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	return NewDBSessions(q, WithClock(clock.Now)), clock, q, id
}

func TestIssuedSessionAuthenticates(t *testing.T) {
	s, clock, _, id := newSessions(t)
	tok, exp, err := s.Issue(ctx, id, "go-test")
	if err != nil {
		t.Fatal(err)
	}
	if want := clock.now.Add(SessionLifetime); !exp.Equal(want) {
		t.Errorf("expiração = %v; want %v", exp, want)
	}
	got, err := s.Authenticate(ctx, tok)
	if err != nil || got != id {
		t.Fatalf("Authenticate = %v, %v; want %v", got, err, id)
	}
	// O token em si nunca é guardado.
	var n int
	if err := testSQL.QueryRowContext(ctx, `SELECT count(*) FROM session WHERE token_hash = $1`, []byte(tok)).Scan(&n); err != nil || n != 0 {
		t.Errorf("token guardado em claro (n=%d, err=%v)", n, err)
	}
}

func TestEachIssueGivesANewToken(t *testing.T) {
	s, _, _, id := newSessions(t)
	a, _, _ := s.Issue(ctx, id, "")
	b, _, _ := s.Issue(ctx, id, "")
	if a == b || a == "" {
		t.Errorf("tokens iguais ou vazios: %q %q", a, b)
	}
}

func TestUnknownTokenIsNoSession(t *testing.T) {
	s, _, _, _ := newSessions(t)
	if _, err := s.Authenticate(ctx, "inexistente"); err != ErrNoSession {
		t.Errorf("err = %v; want ErrNoSession", err)
	}
	if _, err := s.Authenticate(ctx, ""); err != ErrNoSession {
		t.Errorf("token vazio: err = %v; want ErrNoSession", err)
	}
}

func TestExpiredSessionIsNoSession(t *testing.T) {
	s, clock, _, id := newSessions(t)
	tok, _, _ := s.Issue(ctx, id, "")
	clock.now = clock.now.Add(SessionLifetime + time.Second)
	if _, err := s.Authenticate(ctx, tok); err != ErrNoSession {
		t.Errorf("err = %v; want ErrNoSession", err)
	}
}

func TestRevokedSessionIsNoSession(t *testing.T) {
	s, _, _, id := newSessions(t)
	tok, _, _ := s.Issue(ctx, id, "")
	if err := s.Revoke(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, tok); err != ErrNoSession {
		t.Errorf("err = %v; want ErrNoSession", err)
	}
	if err := s.Revoke(ctx, tok); err != nil {
		t.Errorf("revogar de novo deve ser idempotente: %v", err)
	}
}

func TestRevokeAllEndsEverySessionOfTheAccountOnly(t *testing.T) {
	s, _, q, id := newSessions(t)
	other, err := q.CreateLearner(ctx, db.CreateLearnerParams{Email: "bia@example.com", PasswordHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	a, _, _ := s.Issue(ctx, id, "")
	b, _, _ := s.Issue(ctx, id, "")
	c, _, _ := s.Issue(ctx, other.ID, "")
	if err := s.RevokeAll(ctx, id); err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{a, b} {
		if _, err := s.Authenticate(ctx, tok); err != ErrNoSession {
			t.Errorf("sessão revogada ainda vale: %v", err)
		}
	}
	if got, err := s.Authenticate(ctx, c); err != nil || got != other.ID {
		t.Errorf("sessão de outra conta afetada: %v, %v", got, err)
	}
}

func TestSessionRenewsOnlyAfterOneDay(t *testing.T) {
	s, clock, q, id := newSessions(t)
	tok, exp, _ := s.Issue(ctx, id, "")

	clock.now = clock.now.Add(RenewAfter - time.Minute)
	if _, err := s.Authenticate(ctx, tok); err != nil {
		t.Fatal(err)
	}
	row, _ := q.GetSession(ctx, hashToken(tok))
	if !row.ExpiresAt.Equal(exp) {
		t.Errorf("renovou antes de 1 dia: expira %v; want %v", row.ExpiresAt, exp)
	}

	clock.now = clock.now.Add(2 * time.Minute) // agora passou de 1 dia
	if _, err := s.Authenticate(ctx, tok); err != nil {
		t.Fatal(err)
	}
	row, _ = q.GetSession(ctx, hashToken(tok))
	if want := clock.now.Add(SessionLifetime); !row.ExpiresAt.Equal(want) || !row.LastSeenAt.Equal(clock.now) {
		t.Errorf("após renovar: expira %v, visto %v; want %v e %v", row.ExpiresAt, row.LastSeenAt, want, clock.now)
	}
}
