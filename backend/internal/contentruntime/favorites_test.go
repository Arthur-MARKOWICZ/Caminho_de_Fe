package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db/dbtest"
)

// favoritesFixture has lesson "trilha" listed in two trails, a glossary term
// with the same id, a library entry and a timeline event.
func favoritesFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeLessonFile(t, dir, "trilha", "Lição trilha", "", "Corpo.")
	writeLessonFile(t, dir, "fora", "Fora do catálogo", "", "Corpo.")
	catalog := `trails:
  - id: t1
    title: Trilha 1
    courses:
      - id: c1
        title: Curso 1
        modules:
          - id: m1
            title: Módulo 1
            lessons: [trilha]
  - id: t2
    title: Trilha 2
    courses:
      - id: c2
        title: Curso 2
        modules:
          - id: m2
            title: Módulo 2
            lessons: [trilha]
`
	writeFileAt(t, filepath.Join(dir, "catalog.yaml"), catalog)
	writeFileAt(t, filepath.Join(dir, "glossary", "trilha.md"), glossaryTermFile("trilha", "Trilha", "Definição."))
	lib := filepath.Join(dir, "library")
	writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
	writeFileAt(t, filepath.Join(lib, "cruz.md"), libraryEntryFile("cruz", "Cruz", "simbolos", "Sinal.", "Texto."))
	writeFileAt(t, filepath.Join(dir, "timeline", "evento.md"), timelineEventFile("evento", "Evento", "Resumo.", "ano: 1054", "Texto."))
	return dir
}

func listFavorites(t *testing.T, rt *Runtime) []Favorite {
	t.Helper()
	favs, err := rt.ListFavorites(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	return favs
}

func addFavorite(t *testing.T, rt *Runtime, kind FavoriteKind, id string) {
	t.Helper()
	if err := rt.AddFavorite(ctx, testLearner(t, rt), kind, id); err != nil {
		t.Fatalf("AddFavorite(%s, %s): %v", kind, id, err)
	}
	// Keep added_at strictly increasing between calls.
	time.Sleep(2 * time.Millisecond)
}

func TestFavoritingIsIdempotentAndKeyedByKind(t *testing.T) {
	rt := mustLoad(t, favoritesFixture(t))

	addFavorite(t, rt, FavoriteGlossary, "trilha")
	addFavorite(t, rt, FavoriteGlossary, "trilha")

	favs := listFavorites(t, rt)
	if len(favs) != 1 || favs[0].Kind != FavoriteGlossary || favs[0].ID != "trilha" {
		t.Fatalf("favorites = %+v, want only glossary/trilha", favs)
	}
	if favs[0].Title != "Trilha" || !favs[0].Available || favs[0].LessonPath != nil {
		t.Errorf("glossary favorite = %+v, want available with title Trilha and no lesson path", favs[0])
	}

	if err := rt.RemoveFavorite(ctx, testLearner(t, rt), FavoriteLesson, "trilha"); err != nil {
		t.Fatalf("RemoveFavorite of a non-favorite: %v", err)
	}
	if got := listFavorites(t, rt); len(got) != 1 {
		t.Errorf("removing the lesson changed the glossary favorite: %+v", got)
	}
	if err := rt.RemoveFavorite(ctx, testLearner(t, rt), FavoriteGlossary, "trilha"); err != nil {
		t.Fatal(err)
	}
	if got := listFavorites(t, rt); len(got) != 0 {
		t.Errorf("favorites after remove = %+v, want none", got)
	}
}

func TestFavoritingUnknownItemOrKindFails(t *testing.T) {
	rt := mustLoad(t, favoritesFixture(t))

	if err := rt.AddFavorite(ctx, testLearner(t, rt), FavoriteLibrary, "nao-existe"); !errors.Is(err, ErrFavoriteTargetNotFound) {
		t.Errorf("unknown entry err = %v, want ErrFavoriteTargetNotFound", err)
	}
	if err := rt.AddFavorite(ctx, testLearner(t, rt), FavoriteKind("quiz"), "trilha"); !errors.Is(err, ErrInvalidFavoriteKind) {
		t.Errorf("invalid kind err = %v, want ErrInvalidFavoriteKind", err)
	}
	if err := rt.RemoveFavorite(ctx, testLearner(t, rt), FavoriteKind("quiz"), "trilha"); !errors.Is(err, ErrInvalidFavoriteKind) {
		t.Errorf("remove invalid kind err = %v, want ErrInvalidFavoriteKind", err)
	}
	if got := listFavorites(t, rt); len(got) != 0 {
		t.Errorf("favorites = %+v, want none recorded", got)
	}
}

func TestFavoritesListNewestFirstWithResolvedLocations(t *testing.T) {
	rt := mustLoad(t, favoritesFixture(t))

	addFavorite(t, rt, FavoriteLibrary, "cruz")
	addFavorite(t, rt, FavoriteTimeline, "evento")
	addFavorite(t, rt, FavoriteLesson, "fora")
	addFavorite(t, rt, FavoriteLesson, "trilha")

	favs := listFavorites(t, rt)
	var order []string
	for _, f := range favs {
		order = append(order, string(f.Kind)+"/"+f.ID)
	}
	want := []string{"lesson/trilha", "lesson/fora", "timeline/evento", "library/cruz"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}

	lesson := favs[0]
	wantPath := ActivityPath{TrailID: "t1", CourseID: "c1", ModuleID: "m1", LessonID: "trilha"}
	if lesson.LessonPath == nil || *lesson.LessonPath != wantPath {
		t.Errorf("lesson path = %+v, want first catalog path %+v", lesson.LessonPath, wantPath)
	}
	if lesson.Title != "Lição trilha" {
		t.Errorf("lesson title = %q", lesson.Title)
	}
	if off := favs[1]; !off.Available || off.LessonPath != nil {
		t.Errorf("lesson outside catalog = %+v, want available without path", off)
	}
	if favs[2].Title != "Evento" || favs[3].Title != "Cruz" {
		t.Errorf("titles = %q, %q; want Evento, Cruz", favs[2].Title, favs[3].Title)
	}
}

func TestFavoriteOfRemovedItemStaysUnavailableAndRemovable(t *testing.T) {
	dir := favoritesFixture(t)
	store := dbtest.Config(t)

	rt := loadAt(t, dir, store)
	addFavorite(t, rt, FavoriteTimeline, "evento")
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(filepath.Join(dir, "timeline", "evento.md")); err != nil {
		t.Fatal(err)
	}
	rt = loadAt(t, dir, store)
	t.Cleanup(func() { _ = rt.Close() })

	favs := listFavorites(t, rt)
	if len(favs) != 1 || favs[0].Available || favs[0].Title != "" || favs[0].LessonPath != nil {
		t.Fatalf("favorites = %+v, want one unavailable timeline/evento", favs)
	}
	if err := rt.RemoveFavorite(ctx, testLearner(t, rt), FavoriteTimeline, "evento"); err != nil {
		t.Fatalf("RemoveFavorite unavailable: %v", err)
	}
	if got := listFavorites(t, rt); len(got) != 0 {
		t.Errorf("favorites = %+v, want none", got)
	}
}

func TestFavoritingAwardsNoXP(t *testing.T) {
	rt := mustLoad(t, favoritesFixture(t))
	addFavorite(t, rt, FavoriteLibrary, "cruz")
	if err := rt.RecordActivity(ctx, testLearner(t, rt), "t1", "c1", "m1", "trilha"); err != nil {
		t.Fatal(err)
	}
	if got := totalXP(t, rt).Total; got != 0 {
		t.Errorf("total = %d, want 0", got)
	}
}

// The issue's scenario: favorite and earn XP after actions, then reload.
func TestFavoritesAndXPSurviveReload(t *testing.T) {
	dir := quizFixture(t, "pass: 1\n"+twoQuestionQuiz)
	store := dbtest.Config(t)

	rt := loadAt(t, dir, store)
	addFavorite(t, rt, FavoriteLesson, "alpha")
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "beta"); err != nil {
		t.Fatal(err)
	}
	// 1/2 passes with pass: 1 → 50 + lesson 30; then perfect → +50.
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "b"}, {"q2", "false"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), "qa", []Answer{{"q1", "a"}, {"q2", "false"}}); err != nil {
		t.Fatal(err)
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}

	rt = loadAt(t, dir, store)
	t.Cleanup(func() { _ = rt.Close() })

	favs := listFavorites(t, rt)
	if len(favs) != 1 || favs[0].Kind != FavoriteLesson || favs[0].ID != "alpha" || !favs[0].Available {
		t.Errorf("favorites after reload = %+v, want lesson/alpha", favs)
	}
	if got := totalXP(t, rt); got.Total != 160 || got.Level != 2 {
		t.Errorf("XP after reload = %+v, want 160 at level 2", got)
	}
}
