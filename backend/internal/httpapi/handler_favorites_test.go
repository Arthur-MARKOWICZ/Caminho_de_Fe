package httpapi

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestFavoriteWritesReturn204AndErrors(t *testing.T) {
	handler := newTestHandler(t)

	cases := []struct {
		name, method, path string
		status             int
		code               string
	}{
		{"add", http.MethodPut, "/api/v1/favorites/library/como-usar-a-biblioteca", http.StatusNoContent, ""},
		{"add again", http.MethodPut, "/api/v1/favorites/library/como-usar-a-biblioteca", http.StatusNoContent, ""},
		{"unknown id", http.MethodPut, "/api/v1/favorites/library/nao-existe", http.StatusNotFound, favoriteTargetNotFound},
		{"invalid kind", http.MethodPut, "/api/v1/favorites/quiz/primeira-licao", http.StatusBadRequest, invalidFavoriteKind},
		{"remove non-favorite", http.MethodDelete, "/api/v1/favorites/timeline/nao-existe", http.StatusNoContent, ""},
		{"remove invalid kind", http.MethodDelete, "/api/v1/favorites/quiz/primeira-licao", http.StatusBadRequest, invalidFavoriteKind},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(t, handler, c.method, c.path, "")
			if rec.Code != c.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, c.status, rec.Body.String())
			}
			if c.code != "" {
				if got := decode[Error](t, rec).Error; got != c.code {
					t.Errorf("error = %q, want %q", got, c.code)
				}
			}
		})
	}

	list := decode[FavoriteList](t, serve(t, handler, http.MethodGet, "/api/v1/favorites", ""))
	if len(list.Favorites) != 1 || list.Favorites[0].Id != "como-usar-a-biblioteca" {
		t.Errorf("favorites = %+v, want one library entry", list.Favorites)
	}
}

func TestListFavoritesResolvesLessonPathAndEmptyIsArray(t *testing.T) {
	handler := newTestHandler(t)

	empty := serve(t, handler, http.MethodGet, "/api/v1/favorites", "")
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), `"favorites":[]`) {
		t.Fatalf("empty favorites = %d %s, want 200 with []", empty.Code, empty.Body.String())
	}

	for _, path := range []string{
		"/api/v1/favorites/glossary/trilha",
		"/api/v1/favorites/lesson/explorar-o-catalogo",
	} {
		if rec := serve(t, handler, http.MethodPut, path, ""); rec.Code != http.StatusNoContent {
			t.Fatalf("PUT %s = %d %s", path, rec.Code, rec.Body.String())
		}
		time.Sleep(2 * time.Millisecond)
	}

	favs := decode[FavoriteList](t, serve(t, handler, http.MethodGet, "/api/v1/favorites", "")).Favorites
	if len(favs) != 2 {
		t.Fatalf("favorites = %+v, want 2", favs)
	}
	lesson, term := favs[0], favs[1]
	if lesson.Kind != FavoriteKindLesson || !lesson.Available || lesson.Title == nil || lesson.LessonPath == nil {
		t.Fatalf("lesson favorite = %+v", lesson)
	}
	if p := *lesson.LessonPath; p.TrailId != "esboco" || p.CourseId != "primeiros-passos" || p.ModuleId != "bem-vindo" {
		t.Errorf("lesson path = %+v, want first catalog path esboco/primeiros-passos/bem-vindo", p)
	}
	if term.Kind != FavoriteKindGlossary || term.LessonPath != nil || term.Title == nil || *term.Title != "Trilha" {
		t.Errorf("glossary favorite = %+v", term)
	}
}

func TestProgressAndAttemptExposeXP(t *testing.T) {
	handler := newTestHandler(t)

	if !strings.Contains(serve(t, handler, http.MethodGet, "/api/v1/progress", "").Body.String(),
		`"xp":{"level":1,"levelStart":0,"nextLevelAt":100,"total":0}`) {
		t.Error("empty progress xp is not level 1 with 0 XP")
	}

	if rec := serve(t, handler, http.MethodPost, "/api/v1/lessons/explorar-o-catalogo/complete", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("complete = %d %s", rec.Code, rec.Body.String())
	}
	first := decode[QuizAttemptResult](t, serve(t, handler, http.MethodPost, "/api/v1/quizzes/primeira-licao/attempts", wrongAttempt))
	if first.XpAwarded != 50 {
		t.Errorf("wrong attempt xpAwarded = %d, want 50", first.XpAwarded)
	}
	second := decode[QuizAttemptResult](t, serve(t, handler, http.MethodPost, "/api/v1/quizzes/primeira-licao/attempts", perfectAttempt))
	if second.XpAwarded != 80 {
		t.Errorf("perfect attempt xpAwarded = %d, want 80 (50 + lesson 30)", second.XpAwarded)
	}
	third := serve(t, handler, http.MethodPost, "/api/v1/quizzes/primeira-licao/attempts", perfectAttempt)
	if !strings.Contains(third.Body.String(), `"xpAwarded":0`) {
		t.Errorf("repeated perfect attempt body = %s, want xpAwarded 0", third.Body.String())
	}

	xp := decode[Progress](t, serve(t, handler, http.MethodGet, "/api/v1/progress", "")).Xp
	if xp != (XPProgress{Total: 160, Level: 2, LevelStart: 100, NextLevelAt: 300}) {
		t.Errorf("progress xp = %+v, want 160 at level 2 (100..300)", xp)
	}
}
