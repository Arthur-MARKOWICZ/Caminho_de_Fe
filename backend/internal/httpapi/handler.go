package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const lessonNotFound = "lesson_not_found"

func NewRouter(rt *contentruntime.Runtime, webDir string) http.Handler {
	r := chi.NewRouter()
	r.Get("/api/v1/lessons/{id}", getLesson(rt))
	if webDir != "" {
		r.NotFound(spaHandler(webDir))
	}
	return r
}

func spaHandler(webDir string) http.HandlerFunc {
	root := filepath.Clean(webDir)
	fileServer := http.FileServer(http.Dir(root))
	return func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
		full := filepath.Join(root, rel)
		if rel != "" && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
			http.NotFound(w, r)
			return
		}
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "index.html"))
	}
}

func getLesson(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		lesson, err := rt.GetLesson(id)
		if errors.Is(err, contentruntime.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: lessonNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusOK, Lesson{
			BodyMarkdown: lesson.BodyMarkdown,
			Id:           lesson.ID,
			Title:        lesson.Title,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
