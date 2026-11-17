package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestOpenMigratesV1StoreKeepingCompletions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v1.sqlite")

	v1, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(v1, "migrations", 1); err != nil {
		t.Fatalf("goose up to v1: %v", err)
	}
	if _, err := v1.Exec(`INSERT INTO lesson_completion (lesson_id, completed_at) VALUES ('alpha', '2026-11-13T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	_ = v1.Close()

	sqlDB, err := Open(path)
	if err != nil {
		t.Fatalf("Open v1 store: %v", err)
	}
	defer sqlDB.Close()
	q := New(sqlDB)
	ctx := context.Background()

	if _, err := q.GetLessonCompletion(ctx, "alpha"); err != nil {
		t.Errorf("completion lost after migration: %v", err)
	}
	id, err := q.InsertQuizAttempt(ctx, InsertQuizAttemptParams{
		QuizID: "qa", LessonID: "alpha", Correct: 1, Total: 2, Pass: 2, Passed: 0,
		SubmittedAt: "2026-11-14T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("InsertQuizAttempt: %v", err)
	}
	if err := q.InsertQuizAttemptAnswer(ctx, InsertQuizAttemptAnswerParams{
		AttemptID: id, QuestionID: "q1", ChosenOptionID: "b", CorrectOptionID: "a", IsCorrect: 0,
	}); err != nil {
		t.Fatalf("InsertQuizAttemptAnswer: %v", err)
	}
	attempts, err := q.ListQuizAttempts(ctx, "qa")
	if err != nil || len(attempts) != 1 {
		t.Fatalf("ListQuizAttempts = %v, %v; want one", attempts, err)
	}
}

func openAt(t *testing.T, path string, version int64) *sql.DB {
	t.Helper()
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(conn, "migrations", version); err != nil {
		t.Fatalf("goose up to v%d: %v", version, err)
	}
	return conn
}

func TestOpenNewStoreHasEmptyXPLedger(t *testing.T) {
	sqlDB, err := Open(filepath.Join(t.TempDir(), "new.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	total, err := New(sqlDB).SumXP(context.Background())
	if err != nil || total != 0 {
		t.Fatalf("SumXP = %d, %v; want 0", total, err)
	}
}

func TestOpenBackfillsXPFromV2Store(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v2.sqlite")
	v2 := openAt(t, path, 2)
	for _, stmt := range []string{
		`INSERT INTO lesson_completion (lesson_id, completed_at) VALUES ('sem-quiz', '2026-11-13T00:00:00Z')`,
		`INSERT INTO quiz_attempt (quiz_id, lesson_id, correct, total, pass, passed, submitted_at)
		 VALUES ('qz', 'com-quiz', 1, 2, 2, 0, '2026-11-14T00:00:00Z')`,
		`INSERT INTO quiz_attempt (quiz_id, lesson_id, correct, total, pass, passed, submitted_at)
		 VALUES ('qz', 'com-quiz', 2, 2, 2, 1, '2026-11-14T00:01:00Z')`,
		`INSERT INTO lesson_completion (lesson_id, completed_at) VALUES ('com-quiz', '2026-11-14T00:01:00Z')`,
	} {
		if _, err := v2.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	_ = v2.Close()

	sqlDB, err := Open(path)
	if err != nil {
		t.Fatalf("Open v2 store: %v", err)
	}
	ctx := context.Background()
	q := New(sqlDB)
	total, err := q.SumXP(ctx)
	if err != nil || total != 160 {
		t.Fatalf("SumXP = %d, %v; want 160", total, err)
	}
	quiz, err := q.SumQuizXP(ctx, "qz")
	if err != nil || quiz != 100 {
		t.Fatalf("SumQuizXP = %d, %v; want 100", quiz, err)
	}
	var gains []int64
	rows, err := sqlDB.Query(`SELECT xp FROM xp_event WHERE kind = 'quiz' ORDER BY attempt_id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var xp int64
		if err := rows.Scan(&xp); err != nil {
			t.Fatal(err)
		}
		gains = append(gains, xp)
	}
	_ = rows.Close()
	if len(gains) != 2 || gains[0] != 50 || gains[1] != 50 {
		t.Errorf("quiz gains = %v; want [50 50]", gains)
	}

	if err := goose.Down(sqlDB, "migrations"); err != nil {
		t.Fatalf("goose down v3: %v", err)
	}
	if err := goose.Up(sqlDB, "migrations"); err != nil {
		t.Fatalf("goose up again: %v", err)
	}
	total, err = q.SumXP(ctx)
	if err != nil || total != 160 {
		t.Fatalf("SumXP after down/up = %d, %v; want 160", total, err)
	}
	_ = sqlDB.Close()

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	total, err = New(reopened).SumXP(ctx)
	if err != nil || total != 160 {
		t.Fatalf("SumXP after reopen = %d, %v; want 160 (backfill runs once)", total, err)
	}
}
