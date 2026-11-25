package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/contentruntime"
)

func TestGetCatalogFixtureReturns200(t *testing.T) {
	handler := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}

	var got Catalog
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(got.Trails) != 2 {
		t.Fatalf("trails = %d, want 2", len(got.Trails))
	}
	if got.Trails[0].Id != "esboco" {
		t.Errorf("trail[0].id = %q, want esboco", got.Trails[0].Id)
	}
	if got.Trails[1].Id != "navegacao" {
		t.Errorf("trail[1].id = %q, want navegacao", got.Trails[1].Id)
	}
	if len(got.Trails[0].Courses) == 0 || len(got.Trails[0].Courses[0].Modules) == 0 {
		t.Fatalf("esboco missing course/module: %+v", got.Trails[0])
	}
	lessons := got.Trails[0].Courses[0].Modules[0].Lessons
	if len(lessons) != 2 {
		t.Fatalf("esboco lessons = %d, want 2", len(lessons))
	}
	if lessons[0].Id != "primeira-licao" {
		t.Errorf("lesson[0].id = %q, want primeira-licao", lessons[0].Id)
	}
	if lessons[1].Id != "explorar-o-catalogo" {
		t.Errorf("lesson[1].id = %q, want explorar-o-catalogo", lessons[1].Id)
	}
	if lessons[0].Title == "" || lessons[1].Title == "" {
		t.Error("catalog lesson titles are empty")
	}
}

func TestGetLessonFixtureReturns200(t *testing.T) {
	handler := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/lessons/primeira-licao", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}

	var got Lesson
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Id != "primeira-licao" {
		t.Errorf("id = %q, want primeira-licao", got.Id)
	}
	if got.Title == "" {
		t.Error("title is empty")
	}
	if got.BodyMarkdown == "" {
		t.Error("bodyMarkdown is empty")
	}
}

func TestGetProgressEmptyReturns200(t *testing.T) {
	handler := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/progress", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var got Progress
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.LastActivity != nil {
		t.Errorf("lastActivity = %+v, want null", got.LastActivity)
	}
	if got.CompletedLessonIds == nil {
		t.Fatal("completedLessonIds is null, want empty array")
	}
	if len(got.CompletedLessonIds) != 0 {
		t.Errorf("completedLessonIds = %v, want empty", got.CompletedLessonIds)
	}
}

func TestCompleteLessonReturns204AndUnknown404(t *testing.T) {
	handler := newTestHandler(t)

	ok := httptest.NewRecorder()
	handler.ServeHTTP(ok, httptest.NewRequest(http.MethodPost, "/api/v1/lessons/explorar-o-catalogo/complete", nil))
	if ok.Code != http.StatusNoContent {
		t.Fatalf("complete status = %d, want 204; body = %s", ok.Code, ok.Body.String())
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodPost, "/api/v1/lessons/unknown-lesson/complete", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("unknown complete status = %d, want 404; body = %s", missing.Code, missing.Body.String())
	}
	var got Error
	if err := json.Unmarshal(missing.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Error != lessonNotFound {
		t.Errorf("error = %q, want %s", got.Error, lessonNotFound)
	}
}

func TestPutActivityReturns204AndUnknownPath404(t *testing.T) {
	handler := newTestHandler(t)

	body, err := json.Marshal(ActivityPath{
		TrailId:  "esboco",
		CourseId: "primeiros-passos",
		ModuleId: "bem-vindo",
		LessonId: "primeira-licao",
	})
	if err != nil {
		t.Fatal(err)
	}
	ok := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/activity", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(ok, req)
	if ok.Code != http.StatusNoContent {
		t.Fatalf("activity status = %d, want 204; body = %s", ok.Code, ok.Body.String())
	}

	bad, err := json.Marshal(ActivityPath{
		TrailId:  "navegacao",
		CourseId: "catalogo",
		ModuleId: "exploracao",
		LessonId: "primeira-licao",
	})
	if err != nil {
		t.Fatal(err)
	}
	missing := httptest.NewRecorder()
	badReq := httptest.NewRequest(http.MethodPut, "/api/v1/activity", strings.NewReader(string(bad)))
	badReq.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(missing, badReq)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("bad activity status = %d, want 404; body = %s", missing.Code, missing.Body.String())
	}
	var got Error
	if err := json.Unmarshal(missing.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Error != activityPathNotFound {
		t.Errorf("error = %q, want %s", got.Error, activityPathNotFound)
	}
}

func TestCatalogAfterCompleteRemainsContentOnly(t *testing.T) {
	handler := newTestHandler(t)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/lessons/explorar-o-catalogo/complete", nil))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}

	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := raw["completedLessonIds"]; ok {
		t.Fatal("catalog payload includes completedLessonIds")
	}
	if _, ok := raw["lastActivity"]; ok {
		t.Fatal("catalog payload includes lastActivity")
	}
	var got Catalog
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode catalog: %v", err)
	}
	if len(got.Trails) == 0 || got.Trails[0].Title == "" {
		t.Fatalf("catalog missing titles: %+v", got)
	}
	lesson := got.Trails[0].Courses[0].Modules[0].Lessons[0]
	if lesson.Id == "" || lesson.Title == "" {
		t.Errorf("catalog lesson missing id/title: %+v", lesson)
	}
}

func TestGetLessonUnknownReturns404(t *testing.T) {
	handler := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/lessons/unknown-lesson", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}

	var got Error
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Error != lessonNotFound {
		t.Errorf("error = %q, want %s", got.Error, lessonNotFound)
	}
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	rt, err := contentruntime.Load(fixtureContentDir(t), filepath.Join(t.TempDir(), "progress.sqlite"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return NewRouter(rt, "")
}

func TestSingleProcessServesSPAAndLesson(t *testing.T) {
	webDir := t.TempDir()
	index := "<!doctype html><title>Caminhos da Fé</title><p>SPA</p>"
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte(index), 0o644); err != nil {
		t.Fatal(err)
	}

	rt, err := contentruntime.Load(fixtureContentDir(t), filepath.Join(t.TempDir(), "progress.sqlite"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	handler := NewRouter(rt, webDir)

	home := httptest.NewRecorder()
	handler.ServeHTTP(home, httptest.NewRequest(http.MethodGet, "/", nil))
	if home.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", home.Code)
	}
	if !strings.Contains(home.Body.String(), "Caminhos da Fé") {
		t.Fatalf("GET / body = %q, want SPA html", home.Body.String())
	}

	api := httptest.NewRecorder()
	handler.ServeHTTP(api, httptest.NewRequest(http.MethodGet, "/api/v1/lessons/primeira-licao", nil))
	if api.Code != http.StatusOK {
		t.Fatalf("GET lesson status = %d, want 200; body = %s", api.Code, api.Body.String())
	}
}

func fixtureContentDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "contentruntime", "testdata", "fixture"))
}

func TestCatalogAndLessonExposeReadingMinutesAndHasQuiz(t *testing.T) {
	handler := newTestHandler(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("catalog status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	for _, field := range []string{`"readingMinutes":`, `"hasQuiz":`} {
		if !strings.Contains(rec.Body.String(), field) {
			t.Errorf("catalog body missing %s", field)
		}
	}
	var catalog Catalog
	if err := json.Unmarshal(rec.Body.Bytes(), &catalog); err != nil {
		t.Fatalf("decode catalog: %v", err)
	}
	want := map[string]bool{"primeira-licao": true, "explorar-o-catalogo": false}
	for _, lesson := range catalog.Trails[0].Courses[0].Modules[0].Lessons {
		if lesson.ReadingMinutes != 1 {
			t.Errorf("%s readingMinutes = %d, want 1", lesson.Id, lesson.ReadingMinutes)
		}
		if lesson.HasQuiz != want[lesson.Id] {
			t.Errorf("%s hasQuiz = %v, want %v", lesson.Id, lesson.HasQuiz, want[lesson.Id])
		}
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/lessons/primeira-licao", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("lesson status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var lesson Lesson
	if err := json.Unmarshal(rec.Body.Bytes(), &lesson); err != nil {
		t.Fatalf("decode lesson: %v", err)
	}
	if lesson.ReadingMinutes != 1 {
		t.Errorf("lesson readingMinutes = %d, want 1", lesson.ReadingMinutes)
	}
}
