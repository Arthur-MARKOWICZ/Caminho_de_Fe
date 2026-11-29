package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"caminho-de-fe/backend/internal/db/dbtest"
)

func totalXP(t *testing.T, rt *Runtime) XP {
	t.Helper()
	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	return progress.XP
}

func TestScorePercentRoundsHalfUp(t *testing.T) {
	cases := []struct{ correct, total, want int }{
		{0, 3, 0}, {1, 3, 33}, {2, 3, 67}, {3, 3, 100}, {1, 2, 50}, {1, 8, 13}, {5, 8, 63},
	}
	for _, c := range cases {
		if got := scorePercent(c.correct, c.total); got != c.want {
			t.Errorf("scorePercent(%d, %d) = %d, want %d", c.correct, c.total, got, c.want)
		}
	}
}

func TestLevelFromTotalXP(t *testing.T) {
	cases := []struct{ total, level, start, next int }{
		{0, 1, 0, 100}, {99, 1, 0, 100}, {100, 2, 100, 300}, {130, 2, 100, 300},
		{299, 2, 100, 300}, {300, 3, 300, 600}, {1000, 5, 1000, 1500},
	}
	for _, c := range cases {
		got := xpFor(c.total)
		want := XP{Total: c.total, Level: c.level, LevelStart: c.start, NextLevelAt: c.next}
		if got != want {
			t.Errorf("xpFor(%d) = %+v, want %+v", c.total, got, want)
		}
	}
}

func TestEmptyStoreHasZeroXPAtLevelOne(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))
	if got, want := totalXP(t, rt), (XP{Total: 0, Level: 1, LevelStart: 0, NextLevelAt: 100}); got != want {
		t.Errorf("XP = %+v, want %+v", got, want)
	}
}

func TestCompletingLessonAwards30XPOnce(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))

	for i := 0; i < 2; i++ {
		if err := rt.CompleteLesson(ctx, testLearner(t, rt), "beta"); err != nil {
			t.Fatalf("CompleteLesson(beta) #%d: %v", i+1, err)
		}
		if got := totalXP(t, rt).Total; got != 30 {
			t.Errorf("after completion #%d total = %d, want 30", i+1, got)
		}
	}
}

func TestRejectedCompletionsAwardNoXP(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))

	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "alpha"); !errors.Is(err, ErrQuizRequired) {
		t.Fatalf("CompleteLesson(alpha) = %v, want ErrQuizRequired", err)
	}
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("CompleteLesson(missing) = %v, want ErrNotFound", err)
	}
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}}); !errors.Is(err, ErrInvalidAttempt) {
		t.Fatalf("invalid submit = %v, want ErrInvalidAttempt", err)
	}
	if got := totalXP(t, rt).Total; got != 0 {
		t.Errorf("total = %d, want 0", got)
	}
}

func TestQuizAwardsImprovementOverBestScore(t *testing.T) {
	dir := quizFixture(t, twoQuestionQuiz)
	store := dbtest.Config(t)

	rt := loadAt(t, dir, store)
	// 1/2 = 50, fails the default threshold: XP is still paid.
	res, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}, {"q2", "true"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Passed || res.XPAwarded != 50 {
		t.Fatalf("first attempt passed=%v xp=%d, want failed with 50", res.Passed, res.XPAwarded)
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}

	// The quiz grows to three questions (pass 2) before the next attempts.
	writeQuizFile(t, dir, "qa", threeQuestionQuiz)
	rt = loadAt(t, dir, store)
	t.Cleanup(func() { _ = rt.Close() })

	steps := []struct {
		correct int
		want    int
	}{
		{2, 17 + LessonXP}, // 67: improvement 17, and it passes, completing alpha
		{1, 0},             // 33: worse than the best, nothing
		{3, 33},            // 100: improvement 33, lesson already awarded
		{3, 0},             // 100 again: nothing
	}
	for i, s := range steps {
		res, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", threeAnswers(s.correct))
		if err != nil {
			t.Fatal(err)
		}
		if res.XPAwarded != s.want {
			t.Errorf("step %d (%d/3) xpAwarded = %d, want %d", i+1, s.correct, res.XPAwarded, s.want)
		}
	}
	if got := totalXP(t, rt).Total; got != 100+LessonXP {
		t.Errorf("total = %d, want %d (quiz capped at 100 + lesson)", got, 100+LessonXP)
	}
}

func TestFirstPerfectPassAwards130(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))

	res, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}, {"q2", "false"}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Passed || res.XPAwarded != 130 {
		t.Fatalf("passed=%v xp=%d, want passed with 130", res.Passed, res.XPAwarded)
	}
	if got := totalXP(t, rt); got.Total != 130 || got.Level != 2 {
		t.Errorf("XP = %+v, want 130 at level 2", got)
	}
}

func TestXPSurvivesReloadAndLessonRemoval(t *testing.T) {
	dir := quizFixture(t, twoQuestionQuiz)
	store := dbtest.Config(t)

	rt := loadAt(t, dir, store)
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "beta"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}

	// beta leaves the package; its XP stays.
	writeCatalogListing(t, dir, "alpha")
	removeFile(t, filepath.Join(dir, "lessons", "beta.md"))
	rt = loadAt(t, dir, store)
	t.Cleanup(func() { _ = rt.Close() })
	if got := totalXP(t, rt).Total; got != 30 {
		t.Errorf("total after removing beta = %d, want 30", got)
	}
}

func removeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}
