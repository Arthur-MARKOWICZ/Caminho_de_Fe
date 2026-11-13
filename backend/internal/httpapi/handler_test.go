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
	rt, err := contentruntime.Load(repoContentDir(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return NewRouter(rt, "")
}

func TestSingleProcessServesSPAAndLesson(t *testing.T) {
	webDir := t.TempDir()
	index := "<!doctype html><title>Caminhos da Fé</title><p>SPA</p>"
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte(index), 0o644); err != nil {
		t.Fatal(err)
	}

	rt, err := contentruntime.Load(repoContentDir(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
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

func repoContentDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "content"))
}
