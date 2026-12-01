package audit_test

import (
	"context"
	"errors"
	"testing"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"

	"github.com/google/uuid"
)

func open(t *testing.T) (*db.Queries, func() (int64, error), func(context.Context) (txer, error)) {
	t.Helper()
	sqlDB, err := db.Open(context.Background(), dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	q := db.New(sqlDB)
	count := func() (int64, error) { return q.CountAdminAudit(context.Background(), db.CountAdminAuditParams{}) }
	begin := func(ctx context.Context) (txer, error) { return sqlDB.BeginTx(ctx, nil) }
	return q, count, begin
}

type txer interface {
	db.DBTX
	Commit() error
	Rollback() error
}

func ctxWithActor() (context.Context, uuid.UUID) {
	id := uuid.New()
	return audit.WithActor(context.Background(), audit.Actor{Account: id, Channel: audit.ChannelSession}), id
}

func TestRecordCommitsWithAction(t *testing.T) {
	q, count, begin := open(t)
	ctx, actor := ctxWithActor()
	tx, err := begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := audit.Record(ctx, tx, audit.Entry{Action: "account.promote", TargetType: "account", TargetID: "x", Summary: "s"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	rows, err := q.ListAdminAudit(ctx, db.ListAdminAuditParams{Limit: 10})
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %v, %v; want 1", rows, err)
	}
	r := rows[0]
	if r.ActorID != actor || r.Channel != "session" || r.Action != "account.promote" || r.TargetType != "account" || r.TargetID != "x" || r.Summary != "s" || r.CreatedAt.IsZero() {
		t.Errorf("row = %+v", r)
	}
	if n, _ := count(); n != 1 {
		t.Errorf("count = %d", n)
	}
}

// Ação e registro são atômicos: desfazer a transação desfaz os dois.
func TestRecordRollsBackWithAction(t *testing.T) {
	_, count, begin := open(t)
	ctx, _ := ctxWithActor()
	tx, err := begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE acao_teste (n int)`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO acao_teste VALUES (1)`); err != nil {
		t.Fatal(err)
	}
	if err := audit.Record(ctx, tx, audit.Entry{Action: "a", TargetType: "t", TargetID: "1"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n, err := count(); err != nil || n != 0 {
		t.Errorf("count after rollback = %d, %v; want 0", n, err)
	}
}

// Se a ação falha depois do registro (ou o registro falha), nada persiste.
func TestRecordFailureAbortsTransaction(t *testing.T) {
	_, count, begin := open(t)
	ctx, _ := ctxWithActor()
	tx, _ := begin(ctx)
	defer tx.Rollback()
	// canal inválido viola a CHECK: o registro falha e o erro volta ao chamador.
	bad := audit.WithActor(ctx, audit.Actor{Account: uuid.New(), Channel: "outro"})
	if err := audit.Record(bad, tx, audit.Entry{Action: "a"}); err == nil {
		t.Fatal("Record with invalid channel succeeded")
	}
	_ = tx.Rollback()
	if n, _ := count(); n != 0 {
		t.Errorf("count = %d; want 0", n)
	}
}

func TestRecordRequiresActorAndAction(t *testing.T) {
	_, _, begin := open(t)
	ctx, _ := ctxWithActor()
	tx, _ := begin(ctx)
	defer tx.Rollback()
	if err := audit.Record(context.Background(), tx, audit.Entry{Action: "a"}); !errors.Is(err, audit.ErrNoActor) {
		t.Errorf("no actor: err = %v; want ErrNoActor", err)
	}
	if err := audit.Record(ctx, tx, audit.Entry{}); err == nil {
		t.Error("empty action accepted")
	}
}
