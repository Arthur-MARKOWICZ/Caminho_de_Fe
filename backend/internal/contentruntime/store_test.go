package contentruntime

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db/dbtest"
)

// assertRFC3339UTC checks the API timestamp format: RFC 3339, UTC, whole seconds.
func assertRFC3339UTC(t *testing.T, what, value string) {
	t.Helper()
	if _, err := time.Parse(time.RFC3339, value); err != nil {
		t.Errorf("%s = %q is not RFC 3339: %v", what, value, err)
	}
	if !strings.HasSuffix(value, "Z") || strings.Contains(value, ".") {
		t.Errorf("%s = %q; want UTC with whole seconds (…Z, no fraction)", what, value)
	}
}

func TestStoredTimesKeepTheAPIFormat(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, threeQuestionQuiz))

	result, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", threeAnswers(3))
	if err != nil {
		t.Fatal(err)
	}
	assertRFC3339UTC(t, "AttemptResult.SubmittedAt", result.SubmittedAt)

	attempts, err := rt.ListQuizAttempts(ctx, testLearner(t, rt), "qa")
	if err != nil || len(attempts) != 1 {
		t.Fatalf("ListQuizAttempts = %v, %v; want one", attempts, err)
	}
	assertRFC3339UTC(t, "Attempt.SubmittedAt", attempts[0].SubmittedAt)
	if attempts[0].SubmittedAt != result.SubmittedAt {
		t.Errorf("stored SubmittedAt = %q; want %q as returned on submit", attempts[0].SubmittedAt, result.SubmittedAt)
	}

	if err := rt.AddFavorite(ctx, testLearner(t, rt), FavoriteLesson, "beta"); err != nil {
		t.Fatal(err)
	}
	favs, err := rt.ListFavorites(ctx, testLearner(t, rt))
	if err != nil || len(favs) != 1 {
		t.Fatalf("ListFavorites = %v, %v; want one", favs, err)
	}
	// Favorites keep fixed-width microseconds so same-second additions still sort.
	if _, err := time.Parse(favoriteTimeFormat, favs[0].AddedAt); err != nil {
		t.Errorf("Favorite.AddedAt = %q does not match %s: %v", favs[0].AddedAt, favoriteTimeFormat, err)
	}
}

func TestConcurrentCompletionsStayWithinThePool(t *testing.T) {
	const lessons = 10
	dir := t.TempDir()
	ids := make([]string, lessons)
	for i := range ids {
		ids[i] = fmt.Sprintf("l%02d", i)
		writeLessonFile(t, dir, ids[i], "Lição "+ids[i], "", "Corpo.")
	}
	writeCatalogListing(t, dir, ids...)

	store := dbtest.Config(t)
	store.MaxConns = 2
	rt := loadAt(t, dir, store)

	var wg sync.WaitGroup
	errs := make(chan error, lessons)
	for _, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- rt.CompleteLesson(ctx, testLearner(t, rt), id)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("CompleteLesson: %v", err)
		}
	}

	if got := rt.sqlDB.Stats().MaxOpenConnections; got != 2 {
		t.Errorf("MaxOpenConnections = %d; want 2", got)
	}
	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	if len(progress.CompletedLessonIDs) != lessons {
		t.Errorf("completed = %d; want %d", len(progress.CompletedLessonIDs), lessons)
	}
	if progress.XP.Total != lessons*LessonXP {
		t.Errorf("XP = %d; want %d", progress.XP.Total, lessons*LessonXP)
	}
}
