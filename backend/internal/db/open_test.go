package db_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func open(t *testing.T, cfg db.Config) *db.Queries {
	t.Helper()
	sqlDB, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db.New(sqlDB)
}

func TestOpenEmptyDatabaseHasEmptyStore(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	total, err := q.SumXP(ctx)
	if err != nil || total != 0 {
		t.Fatalf("SumXP = %d, %v; want 0", total, err)
	}
	completions, err := q.ListLessonCompletions(ctx)
	if err != nil || len(completions) != 0 {
		t.Fatalf("ListLessonCompletions = %v, %v; want none", completions, err)
	}
}

func TestOpenTwiceKeepsData(t *testing.T) {
	cfg := dbtest.Config(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	if err := open(t, cfg).InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{LessonID: "alpha", CompletedAt: at}); err != nil {
		t.Fatal(err)
	}
	got, err := open(t, cfg).GetLessonCompletion(ctx, "alpha")
	if err != nil {
		t.Fatalf("completion lost on second Open: %v", err)
	}
	if !got.CompletedAt.Equal(at) {
		t.Errorf("CompletedAt = %v; want %v", got.CompletedAt, at)
	}
}

func TestMigrationsGoDownAndUpAgain(t *testing.T) {
	cfg := dbtest.Config(t)
	ctx := context.Background()
	sqlDB, err := db.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	p, err := db.NewMigrationProvider(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if total, err := db.New(sqlDB).SumXP(ctx); err != nil || total != 0 {
		t.Fatalf("SumXP after down/up = %d, %v", total, err)
	}
}

func TestLessonXPIsAwardedOnce(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Second)
	for i, want := range []int64{1, 0} {
		n, err := q.InsertLessonXP(ctx, db.InsertLessonXPParams{SourceID: "alpha", CreatedAt: at})
		if err != nil || n != want {
			t.Fatalf("InsertLessonXP #%d = %d, %v; want %d", i+1, n, err, want)
		}
	}
}

func TestOpenWithoutURL(t *testing.T) {
	_, err := db.Open(context.Background(), db.Config{})
	if !errors.Is(err, db.ErrMissingURL) || !strings.Contains(err.Error(), "DATABASE_URL não definida") {
		t.Fatalf("err = %v; want ErrMissingURL", err)
	}
}

func TestOpenUnreachableDatabaseHidesPassword(t *testing.T) {
	// Porta 1 no loopback: nada escuta ali, a conexão é recusada na hora.
	_, err := db.Open(context.Background(), db.Config{URL: "postgres://caminhos:segredo-super@127.0.0.1:1/caminhos?connect_timeout=2"})
	if err == nil {
		t.Fatal("Open succeeded against a closed port")
	}
	if strings.Contains(err.Error(), "segredo-super") {
		t.Fatalf("error leaks the password: %v", err)
	}
	if !strings.Contains(err.Error(), "127.0.0.1:1") {
		t.Errorf("error should name the server: %v", err)
	}
}

func TestOpenErrorKeepsShortPasswordWordsIntact(t *testing.T) {
	// Senha "p": a mensagem do driver ("dial tcp …") não pode virar "dial tcxxxxx".
	_, err := db.Open(context.Background(), db.Config{URL: "postgres://u:p@127.0.0.1:1/x?connect_timeout=2"})
	if err == nil {
		t.Fatal("Open succeeded against a closed port")
	}
	if strings.Contains(err.Error(), "u:p@") || !strings.Contains(err.Error(), "dial tcp") {
		t.Fatalf("error = %v; want password hidden and driver text intact", err)
	}
}

func TestOpenBoundsConnections(t *testing.T) {
	cfg := dbtest.Config(t)
	cfg.MaxConns = 3
	sqlDB, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if got := sqlDB.Stats().MaxOpenConnections; got != 3 {
		t.Errorf("MaxOpenConnections = %d; want 3", got)
	}

	cfg.MaxConns = 0
	def, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer def.Close()
	if got := def.Stats().MaxOpenConnections; got != db.DefaultMaxConns {
		t.Errorf("default MaxOpenConnections = %d; want %d", got, db.DefaultMaxConns)
	}
}

func TestContentTablesStartEmpty(t *testing.T) {
	q := open(t, dbtest.Config(t))
	total, err := q.CountContentItems(context.Background())
	if err != nil || total != 0 {
		t.Fatalf("CountContentItems = %d, %v; want 0", total, err)
	}
}

func TestPublishingAnotherItemsVersionIsRefused(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Second)
	for _, path := range []string{"lessons/a.md", "lessons/b.md"} {
		if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: path, CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	vb, err := q.InsertContentVersion(ctx, db.InsertContentVersionParams{Path: "lessons/b.md", Body: "b", Origin: "seed", CreatedAt: at})
	if err != nil {
		t.Fatal(err)
	}

	err = q.PublishContentVersion(ctx, db.PublishContentVersionParams{Path: "lessons/a.md", PublishedVersionID: sql.NullInt64{Int64: vb, Valid: true}})
	if err == nil {
		t.Fatal("publishing b's version on a succeeded, want a foreign key error")
	}
	if err := q.PublishContentVersion(ctx, db.PublishContentVersionParams{Path: "lessons/b.md", PublishedVersionID: sql.NullInt64{Int64: vb, Valid: true}}); err != nil {
		t.Fatalf("publishing b's own version: %v", err)
	}
}

func TestContentVersionOriginIsChecked(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Second)
	if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: "catalog.yaml", CreatedAt: at}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.InsertContentVersion(ctx, db.InsertContentVersionParams{Path: "catalog.yaml", Body: "x", Origin: "magic", CreatedAt: at}); err == nil {
		t.Fatal("origin magic accepted, want CHECK violation")
	}
}
