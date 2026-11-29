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

	"github.com/google/uuid"
)

func openDB(t *testing.T, cfg db.Config) *sql.DB {
	t.Helper()
	sqlDB, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return sqlDB
}

func open(t *testing.T, cfg db.Config) *db.Queries {
	t.Helper()
	return db.New(openDB(t, cfg))
}

func newLearner(t *testing.T, q *db.Queries, email string) uuid.UUID {
	t.Helper()
	row, err := q.CreateLearner(context.Background(), db.CreateLearnerParams{Email: email, PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("CreateLearner %s: %v", email, err)
	}
	return row.ID
}

func TestOpenEmptyDatabaseHasEmptyStore(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	id := newLearner(t, q, "a@example.com")
	total, err := q.SumXP(ctx, id)
	if err != nil || total != 0 {
		t.Fatalf("SumXP = %d, %v; want 0", total, err)
	}
	completions, err := q.ListLessonCompletions(ctx, id)
	if err != nil || len(completions) != 0 {
		t.Fatalf("ListLessonCompletions = %v, %v; want none", completions, err)
	}
}

func TestOpenTwiceKeepsData(t *testing.T) {
	cfg := dbtest.Config(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	first := open(t, cfg)
	id := newLearner(t, first, "a@example.com")
	if err := first.InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{LearnerID: id, LessonID: "alpha", CompletedAt: at}); err != nil {
		t.Fatal(err)
	}
	got, err := open(t, cfg).GetLessonCompletion(ctx, db.GetLessonCompletionParams{LearnerID: id, LessonID: "alpha"})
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
	q := db.New(sqlDB)
	if total, err := q.SumXP(ctx, newLearner(t, q, "a@example.com")); err != nil || total != 0 {
		t.Fatalf("SumXP after down/up = %d, %v", total, err)
	}
}

func TestLessonXPIsAwardedOnce(t *testing.T) {
	q := open(t, dbtest.Config(t))
	ctx := context.Background()
	id := newLearner(t, q, "a@example.com")
	at := time.Now().UTC().Truncate(time.Second)
	for i, want := range []int64{1, 0} {
		n, err := q.InsertLessonXP(ctx, db.InsertLessonXPParams{LearnerID: id, SourceID: "alpha", CreatedAt: at})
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

// Duas contas guardam a mesma lição, o mesmo favorito e o mesmo source_id de
// XP; apagar a conta apaga os dados dela e só os dela.
func TestAccountsShareKeysAndDeletionCascades(t *testing.T) {
	sqlDB := openDB(t, dbtest.Config(t))
	q := db.New(sqlDB)
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Second)
	a := newLearner(t, q, "a@example.com")
	b := newLearner(t, q, "b@example.com")

	for _, id := range []uuid.UUID{a, b} {
		if err := q.InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{LearnerID: id, LessonID: "alpha", CompletedAt: at}); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertFavorite(ctx, db.InsertFavoriteParams{LearnerID: id, Kind: "lesson", ItemID: "alpha", AddedAt: at}); err != nil {
			t.Fatal(err)
		}
		if n, err := q.InsertLessonXP(ctx, db.InsertLessonXPParams{LearnerID: id, SourceID: "alpha", CreatedAt: at}); err != nil || n != 1 {
			t.Fatalf("InsertLessonXP = %d, %v; want 1 para cada conta", n, err)
		}
		attempt, err := q.InsertQuizAttempt(ctx, db.InsertQuizAttemptParams{LearnerID: id, QuizID: "qa", LessonID: "alpha", Correct: 1, Total: 1, Pass: 1, Passed: true, SubmittedAt: at})
		if err != nil {
			t.Fatal(err)
		}
		if err := q.InsertQuizAttemptAnswer(ctx, db.InsertQuizAttemptAnswerParams{AttemptID: attempt, QuestionID: "q1", ChosenOptionID: "a", CorrectOptionID: "a", IsCorrect: true}); err != nil {
			t.Fatal(err)
		}
		if err := q.UpsertLastActivity(ctx, db.UpsertLastActivityParams{LearnerID: id, TrailID: "t", CourseID: "c", ModuleID: "m", LessonID: "alpha", UpdatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := q.CreateLearner(ctx, db.CreateLearnerParams{Email: "a@example.com", PasswordHash: "x"}); err == nil {
		t.Error("e-mail duplicado aceito")
	}
	if _, err := q.CreateLearner(ctx, db.CreateLearnerParams{Email: "C@Example.com", PasswordHash: "x"}); err == nil {
		t.Error("e-mail fora da forma normalizada aceito")
	}
	if row, err := q.GetLearnerByID(ctx, a); err != nil || row.Role != "learner" {
		t.Errorf("papel padrão = %q, %v; want learner", row.Role, err)
	}

	if err := q.InsertSession(ctx, db.InsertSessionParams{TokenHash: []byte("h"), LearnerID: a, CreatedAt: at, ExpiresAt: at.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM learner WHERE id = $1`, a); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"lesson_completion", "favorite", "xp_event", "quiz_attempt", "last_activity", "session"} {
		var onlyA, total int
		_ = sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE learner_id = $1`, a).Scan(&onlyA)
		_ = sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM `+table).Scan(&total)
		if onlyA != 0 {
			t.Errorf("%s: dados da conta apagada continuam (%d)", table, onlyA)
		}
		if table != "session" && total != 1 {
			t.Errorf("%s: %d linhas após apagar A; want 1 (a de B)", table, total)
		}
	}
	var answers int
	if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM quiz_attempt_answer`).Scan(&answers); err != nil || answers != 1 {
		t.Errorf("quiz_attempt_answer = %d, %v; want 1", answers, err)
	}
}
