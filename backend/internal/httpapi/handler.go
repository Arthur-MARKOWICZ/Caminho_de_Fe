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
const activityPathNotFound = "activity_path_not_found"
const quizRequired = "quiz_required"

func NewRouter(rt *contentruntime.Runtime, webDir string) http.Handler {
	r := chi.NewRouter()
	r.Get("/api/v1/catalog", getCatalog(rt))
	r.Get("/api/v1/progress", getProgress(rt))
	r.Get("/api/v1/lessons/{id}", getLesson(rt))
	r.Post("/api/v1/lessons/{id}/complete", completeLesson(rt))
	r.Put("/api/v1/activity", putActivity(rt))
	r.Get("/api/v1/quizzes/{id}", getQuiz(rt))
	r.Get("/api/v1/quizzes/{id}/attempts", listQuizAttempts(rt))
	r.Post("/api/v1/quizzes/{id}/attempts", submitQuizAttempt(rt))
	r.Get("/api/v1/library", getLibrary(rt))
	r.Get("/api/v1/library/{id}", getLibraryEntry(rt))
	r.Get("/api/v1/glossary", getGlossary(rt))
	r.Get("/api/v1/timeline", getTimeline(rt))
	r.Get("/api/v1/timeline/{id}", getTimelineEvent(rt))
	r.Get("/api/v1/favorites", listFavorites(rt))
	r.Put("/api/v1/favorites/{kind}/{id}", addFavorite(rt))
	r.Delete("/api/v1/favorites/{kind}/{id}", removeFavorite(rt))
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

func getCatalog(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		catalog, err := rt.GetCatalog()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusOK, toAPICatalog(catalog))
	}
}

func toAPICatalog(catalog contentruntime.Catalog) Catalog {
	trails := make([]CatalogTrail, 0, len(catalog.Trails))
	for _, trail := range catalog.Trails {
		trails = append(trails, toAPITrail(trail))
	}
	return Catalog{Trails: trails}
}

func toAPITrail(trail contentruntime.Trail) CatalogTrail {
	courses := make([]CatalogCourse, 0, len(trail.Courses))
	for _, course := range trail.Courses {
		courses = append(courses, toAPICourse(course))
	}
	return CatalogTrail{Id: trail.ID, Title: trail.Title, Courses: courses}
}

func toAPICourse(course contentruntime.Course) CatalogCourse {
	modules := make([]CatalogModule, 0, len(course.Modules))
	for _, mod := range course.Modules {
		modules = append(modules, toAPIModule(mod))
	}
	return CatalogCourse{Id: course.ID, Title: course.Title, Modules: modules}
}

func toAPIModule(mod contentruntime.Module) CatalogModule {
	lessons := make([]CatalogLesson, 0, len(mod.Lessons))
	for _, lesson := range mod.Lessons {
		lessons = append(lessons, CatalogLesson{
			Id:             lesson.ID,
			Title:          lesson.Title,
			ReadingMinutes: lesson.ReadingMinutes,
			HasQuiz:        lesson.HasQuiz,
		})
	}
	return CatalogModule{Id: mod.ID, Title: mod.Title, Lessons: lessons}
}

func getProgress(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		progress, err := rt.Progress()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		writeJSON(w, http.StatusOK, toAPIProgress(progress))
	}
}

func completeLesson(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		err := rt.CompleteLesson(id)
		if errors.Is(err, contentruntime.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: lessonNotFound})
			return
		}
		if errors.Is(err, contentruntime.ErrQuizRequired) {
			writeJSON(w, http.StatusConflict, Error{Error: quizRequired})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func putActivity(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body ActivityPath
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, Error{Error: "invalid_body"})
			return
		}
		err := rt.RecordActivity(body.TrailId, body.CourseId, body.ModuleId, body.LessonId)
		if errors.Is(err, contentruntime.ErrInvalidActivity) {
			writeJSON(w, http.StatusNotFound, Error{Error: activityPathNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func toAPIProgress(progress contentruntime.Progress) Progress {
	ids := progress.CompletedLessonIDs
	if ids == nil {
		ids = []string{}
	}
	last := toAPIActivityPath(progress.LastActivity)
	trails := make([]ProgressTrail, 0, len(progress.Trails))
	for _, trail := range progress.Trails {
		trails = append(trails, toAPIProgressTrail(trail))
	}
	quizzes := make([]QuizProgress, 0, len(progress.Quizzes))
	for _, qp := range progress.Quizzes {
		quizzes = append(quizzes, QuizProgress{
			QuizId:      qp.QuizID,
			LessonId:    qp.LessonID,
			State:       QuizState(qp.State),
			BestCorrect: qp.BestCorrect,
			BestTotal:   qp.BestTotal,
		})
	}
	return Progress{
		CompletedLessonIds: ids,
		LastActivity:       last,
		Trails:             trails,
		Quizzes:            quizzes,
		Xp: XPProgress{
			Total:       progress.XP.Total,
			Level:       progress.XP.Level,
			LevelStart:  progress.XP.LevelStart,
			NextLevelAt: progress.XP.NextLevelAt,
		},
	}
}

func toAPIActivityPath(path *contentruntime.ActivityPath) *ActivityPath {
	if path == nil {
		return nil
	}
	return &ActivityPath{
		TrailId:  path.TrailID,
		CourseId: path.CourseID,
		ModuleId: path.ModuleID,
		LessonId: path.LessonID,
	}
}

func toAPIProgressTrail(trail contentruntime.ProgressTrail) ProgressTrail {
	courses := make([]ProgressCourse, 0, len(trail.Courses))
	for _, course := range trail.Courses {
		courses = append(courses, toAPIProgressCourse(course))
	}
	return ProgressTrail{
		Id:        trail.ID,
		Completed: trail.Completed,
		Total:     trail.Total,
		Courses:   courses,
	}
}

func toAPIProgressCourse(course contentruntime.ProgressCourse) ProgressCourse {
	modules := make([]ProgressModule, 0, len(course.Modules))
	for _, mod := range course.Modules {
		modules = append(modules, ProgressModule{
			Id:        mod.ID,
			Completed: mod.Completed,
			Total:     mod.Total,
		})
	}
	return ProgressCourse{
		Id:        course.ID,
		Completed: course.Completed,
		Total:     course.Total,
		Modules:   modules,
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
			BodyMarkdown:   lesson.BodyMarkdown,
			Id:             lesson.ID,
			Title:          lesson.Title,
			ReadingMinutes: lesson.ReadingMinutes,
			QuizId:         optionalString(lesson.QuizID),
			Editorial:      toAPIEditorial(lesson.Editorial),
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
