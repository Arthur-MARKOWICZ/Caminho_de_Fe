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
