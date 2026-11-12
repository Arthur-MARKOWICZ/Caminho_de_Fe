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
