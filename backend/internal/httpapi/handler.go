package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const lessonNotFound = "lesson_not_found"
const activityPathNotFound = "activity_path_not_found"
const quizRequired = "quiz_required"

// RouterOptions ajusta dependências injetáveis (logger, ping, rota de panic de teste).
type RouterOptions struct {
	Logger *slog.Logger
	// Ping verifica o banco para GET /healthz; nil usa rt.DB().PingContext.
	Ping func(context.Context) error
	// MountPanicRoute, só para testes, expõe GET /__test/panic.
	MountPanicRoute bool
	// PublicBaseURL é a origem pública (https://host, sem barra final) usada em
	// canonical, og:* e sitemap; vazia omite essas URLs e o sitemap responde 404.
	PublicBaseURL string
}

// NewRouter monta as rotas. Leitura de conteúdo e envio de quiz são públicos;
// as rotas do aprendiz exigem sessão (401 auth_required).
func NewRouter(rt *contentruntime.Runtime, a *auth.Auth, webDir string) http.Handler {
	return NewRouterWith(rt, a, webDir, RouterOptions{})
}

// NewRouterWith é NewRouter com opções (logger, ping, rotas de teste).
func NewRouterWith(rt *contentruntime.Runtime, a *auth.Auth, webDir string, opts RouterOptions) http.Handler {
	ping := opts.Ping
	if ping == nil {
		db := rt.DB()
		ping = db.PingContext
	}

	r := chi.NewRouter()
	r.Use(recoverJSON, securityHeaders, accessLog(opts.Logger), apiNoStore)

	r.Get("/healthz", healthz(ping))
	if opts.MountPanicRoute {
		r.Get("/__test/panic", func(http.ResponseWriter, *http.Request) {
			panic("test panic")
		})
	}

	r.Get("/robots.txt", robotsTxt(opts.PublicBaseURL))
	r.Get("/sitemap.xml", sitemapXML(rt, opts.PublicBaseURL))

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(a.CheckOrigin, a.Identify, limitMutations(a))

		r.Post("/auth/register", registerLearner(a))
		r.Post("/auth/login", loginLearner(a))
		r.With(a.Require).Post("/auth/logout", logoutLearner(a))
		r.With(a.Require).Get("/auth/me", getMe(a))

		r.Get("/catalog", getCatalog(rt))
		r.Get("/lessons/{id}", getLesson(rt))
		r.Get("/quizzes/{id}", getQuiz(rt))
		r.With(limitByIP(a, func() auth.Limiter { return a.Limits.QuizIP })).Post("/quizzes/{id}/attempts", submitQuizAttempt(rt))
		r.With(limitByIP(a, func() auth.Limiter { return a.Limits.ReportIP })).Post("/reports", submitReport(rt))
		r.Get("/search", searchContent(rt))
		r.Get("/library", getLibrary(rt))
		r.Get("/library/{id}", getLibraryEntry(rt))
		r.Get("/glossary", getGlossary(rt))
		r.Get("/prayers", getPrayers(rt))
		r.Get("/prayers/{id}", getPrayer(rt))
		r.Get("/saints", getSaints(rt))
		r.Get("/saints/{id}", getSaint(rt))
		r.Get("/sins", getSins(rt))
		r.Get("/sins/{id}", getSin(rt))
		r.Get("/devotions", getDevotions(rt))
		r.Get("/devotions/{id}", getDevotion(rt))
		r.Get("/virtues", getVirtues(rt))
		r.Get("/virtues/{id}", getVirtue(rt))
		r.Get("/timeline", getTimeline(rt))
		r.Get("/timeline/{id}", getTimelineEvent(rt))

		mountAdmin(r, a, adminRoutes(rt))

		r.Group(func(r chi.Router) {
			r.Use(a.Require)
			r.Get("/progress", getProgress(rt))
			r.Post("/lessons/{id}/complete", completeLesson(rt))
			r.Put("/activity", putActivity(rt))
			r.Get("/quizzes/{id}/attempts", listQuizAttempts(rt))
			r.Get("/favorites", listFavorites(rt))
			r.Put("/favorites/{kind}/{id}", addFavorite(rt))
			r.Delete("/favorites/{kind}/{id}", removeFavorite(rt))
		})
	})
	if webDir != "" {
		r.NotFound(spaHandler(webDir, rt, opts.PublicBaseURL))
	}
	return r
}

func spaHandler(webDir string, rt *contentruntime.Runtime, baseURL string) http.HandlerFunc {
	root := filepath.Clean(webDir)
	tpl := &indexTemplate{path: filepath.Join(root, "index.html")}
	fileServer := http.FileServer(http.Dir(root))
	return func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
		full := filepath.Join(root, rel)
		if rel != "" && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
			http.NotFound(w, r)
			return
		}
		if info, err := os.Stat(full); err == nil && !info.IsDir() && rel != "index.html" {
			setSPACacheControl(w, rel)
			fileServer.ServeHTTP(w, r)
			return
		}
		urlPath := r.URL.Path
		if rel == "index.html" {
			urlPath = "/"
		}
		if !serveIndex(w, tpl, rt, baseURL, urlPath) {
			http.NotFound(w, r)
		}
	}
}

func setSPACacheControl(w http.ResponseWriter, rel string) {
	switch {
	case strings.HasPrefix(rel, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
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
		progress, err := rt.Progress(r.Context(), learnerOf(r))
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
		err := rt.CompleteLesson(r.Context(), learnerOf(r), id)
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
		if !decodeJSON(w, r, &body, maxJSONBody, "invalid_body") {
			return
		}
		err := rt.RecordActivity(r.Context(), learnerOf(r), body.TrailId, body.CourseId, body.ModuleId, body.LessonId)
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
			Related:        toAPIRelated(lesson.Related),
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
