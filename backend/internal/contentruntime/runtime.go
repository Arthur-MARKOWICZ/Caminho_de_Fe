package contentruntime

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"caminho-de-fe/backend/internal/db"

	"gopkg.in/yaml.v3"
)

var ErrNotFound = errors.New("lesson not found")
var ErrInvalidCatalog = errors.New("invalid catalog")
var ErrInvalidActivity = errors.New("invalid activity path")

type Lesson struct {
	ID           string
	Title        string
	BodyMarkdown string
	QuizID       string
	Editorial    Editorial
	// ReadingMinutes is computed once from BodyMarkdown when the package loads.
	ReadingMinutes int
}

type CatalogLesson struct {
	ID             string
	Title          string
	ReadingMinutes int
	HasQuiz        bool
}

type Module struct {
	ID      string
	Title   string
	Lessons []CatalogLesson
}

type Course struct {
	ID      string
	Title   string
	Modules []Module
}

type Trail struct {
	ID      string
	Title   string
	Courses []Course
}

type Catalog struct {
	Trails []Trail
}

type ActivityPath struct {
	TrailID  string
	CourseID string
	ModuleID string
	LessonID string
}

type ProgressNode struct {
	ID        string
	Completed int
	Total     int
}

type ProgressModule struct {
	ProgressNode
}

type ProgressCourse struct {
	ProgressNode
	Modules []ProgressModule
}

type ProgressTrail struct {
	ProgressNode
	Courses []ProgressCourse
}

type Progress struct {
	CompletedLessonIDs []string
	LastActivity       *ActivityPath
	Trails             []ProgressTrail
	Quizzes            []QuizProgress
	XP                 XP
}

type Runtime struct {
	lessons  map[string]Lesson
	quizzes  map[string]Quiz
	catalog  Catalog
	library  library
	glossary []GlossaryTerm
	timeline timeline
	sqlDB    *sql.DB
	queries  *db.Queries
}

type frontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string `yaml:"id"`
	Title                string `yaml:"title"`
	Quiz                 string `yaml:"quiz"`
}

type catalogFile struct {
	Trails []trailFile `yaml:"trails"`
}

type trailFile struct {
	ID      string       `yaml:"id"`
	Title   string       `yaml:"title"`
	Courses []courseFile `yaml:"courses"`
}

type courseFile struct {
	ID      string       `yaml:"id"`
	Title   string       `yaml:"title"`
	Modules []moduleFile `yaml:"modules"`
}

type moduleFile struct {
	ID      string   `yaml:"id"`
	Title   string   `yaml:"title"`
	Lessons []string `yaml:"lessons"`
}

// Load reads the content package in contentDir and opens the learner store
// described by store, applying pending migrations.
func Load(contentDir string, store db.Config) (*Runtime, error) {
	lessonsDir := filepath.Join(contentDir, "lessons")
	if _, err := os.Stat(lessonsDir); err != nil {
		return nil, fmt.Errorf("content lessons dir %s: %w", lessonsDir, err)
	}

	pattern := filepath.Join(lessonsDir, "*.md")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("list lessons in %s: %w", contentDir, err)
	}

	rt := &Runtime{lessons: make(map[string]Lesson, len(files))}
	for _, file := range files {
		lesson, err := parseLessonFile(file)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", file, err)
		}
		rt.lessons[lesson.ID] = lesson
	}

	quizzes, err := loadQuizzes(contentDir, rt.lessons)
	if err != nil {
		return nil, err
	}
	rt.quizzes = quizzes

	catalog, err := loadCatalog(contentDir, rt.lessons)
	if err != nil {
		return nil, err
	}
	rt.catalog = catalog

	lib, err := loadLibrary(contentDir)
	if err != nil {
		return nil, err
	}
	rt.library = lib

	glossary, err := loadGlossary(contentDir)
	if err != nil {
		return nil, err
	}
	rt.glossary = glossary

	tl, err := loadTimeline(contentDir)
	if err != nil {
		return nil, err
	}
	rt.timeline = tl

	sqlDB, err := db.Open(context.Background(), store)
	if err != nil {
		return nil, err
	}
	rt.sqlDB = sqlDB
	rt.queries = db.New(sqlDB)
	return rt, nil
}

func (r *Runtime) Close() error {
	if r == nil || r.sqlDB == nil {
		return nil
	}
	return r.sqlDB.Close()
}

func loadCatalog(contentDir string, lessons map[string]Lesson) (Catalog, error) {
	path := filepath.Join(contentDir, "catalog.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, fmt.Errorf("%w: read %s: %v", ErrInvalidCatalog, path, err)
	}

	var file catalogFile
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return Catalog{}, fmt.Errorf("%w: parse %s: %w", ErrInvalidCatalog, path, err)
	}

	catalog := Catalog{Trails: make([]Trail, 0, len(file.Trails))}
	for _, t := range file.Trails {
		trail, err := resolveTrail(t, lessons)
		if err != nil {
			return Catalog{}, err
		}
		catalog.Trails = append(catalog.Trails, trail)
	}
	return catalog, nil
}

func resolveTrail(t trailFile, lessons map[string]Lesson) (Trail, error) {
	if t.ID == "" || t.Title == "" {
		return Trail{}, fmt.Errorf("%w: trail missing id or title", ErrInvalidCatalog)
	}
	trail := Trail{ID: t.ID, Title: t.Title, Courses: make([]Course, 0, len(t.Courses))}
	for _, c := range t.Courses {
		course, err := resolveCourse(c, lessons)
		if err != nil {
			return Trail{}, err
		}
		trail.Courses = append(trail.Courses, course)
	}
	return trail, nil
}

func resolveCourse(c courseFile, lessons map[string]Lesson) (Course, error) {
	if c.ID == "" || c.Title == "" {
		return Course{}, fmt.Errorf("%w: course missing id or title", ErrInvalidCatalog)
	}
	course := Course{ID: c.ID, Title: c.Title, Modules: make([]Module, 0, len(c.Modules))}
	for _, m := range c.Modules {
		mod, err := resolveModule(m, lessons)
		if err != nil {
			return Course{}, err
		}
		course.Modules = append(course.Modules, mod)
	}
	return course, nil
}

func resolveModule(m moduleFile, lessons map[string]Lesson) (Module, error) {
	if m.ID == "" || m.Title == "" {
		return Module{}, fmt.Errorf("%w: module missing id or title", ErrInvalidCatalog)
	}
	mod := Module{ID: m.ID, Title: m.Title, Lessons: make([]CatalogLesson, 0, len(m.Lessons))}
	for _, lessonID := range m.Lessons {
		lesson, ok := lessons[lessonID]
		if !ok {
			return Module{}, fmt.Errorf("%w: lesson %q not in package", ErrInvalidCatalog, lessonID)
		}
		mod.Lessons = append(mod.Lessons, CatalogLesson{
			ID:             lesson.ID,
			Title:          lesson.Title,
			ReadingMinutes: lesson.ReadingMinutes,
			HasQuiz:        lesson.QuizID != "",
		})
	}
	return mod, nil
}

func (r *Runtime) GetLesson(id string) (Lesson, error) {
	lesson, ok := r.lessons[id]
	if !ok {
		return Lesson{}, ErrNotFound
	}
	return lesson, nil
}

func (r *Runtime) GetCatalog() (Catalog, error) {
	return r.catalog, nil
}

func (r *Runtime) CompleteLesson(id string) error {
	lesson, err := r.GetLesson(id)
	if err != nil {
		return err
	}
	if lesson.QuizID != "" {
		return ErrQuizRequired
	}
	ctx := context.Background()
	at := nowSecond()

	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin complete %s: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	q := r.queries.WithTx(tx)

	if err := q.InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{LessonID: id, CompletedAt: at}); err != nil {
		return fmt.Errorf("complete lesson %s: %w", id, err)
	}
	if _, err := awardLessonXP(ctx, q, id, at); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit complete %s: %w", id, err)
	}
	return nil
}

func (r *Runtime) RecordActivity(trailID, courseID, moduleID, lessonID string) error {
	if !r.listsLesson(trailID, courseID, moduleID, lessonID) {
		return ErrInvalidActivity
	}
	return r.queries.UpsertLastActivity(context.Background(), db.UpsertLastActivityParams{
		TrailID:   trailID,
		CourseID:  courseID,
		ModuleID:  moduleID,
		LessonID:  lessonID,
		UpdatedAt: nowSecond(),
	})
}

func (r *Runtime) listsLesson(trailID, courseID, moduleID, lessonID string) bool {
	for _, trail := range r.catalog.Trails {
		if trail.ID != trailID {
			continue
		}
		for _, course := range trail.Courses {
			if course.ID != courseID {
				continue
			}
			for _, mod := range course.Modules {
				if mod.ID != moduleID {
					continue
				}
				for _, lesson := range mod.Lessons {
					if lesson.ID == lessonID {
						return true
					}
				}
			}
		}
	}
	return false
}

func (r *Runtime) Progress() (Progress, error) {
	ctx := context.Background()
	rows, err := r.queries.ListLessonCompletions(ctx)
	if err != nil {
		return Progress{}, err
	}
	ids := make([]string, 0, len(rows))
	completed := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		ids = append(ids, row.LessonID)
		completed[row.LessonID] = struct{}{}
	}

	last, err := r.lastActivity(ctx)
	if err != nil {
		return Progress{}, err
	}

	quizzes, err := r.quizProgress(ctx)
	if err != nil {
		return Progress{}, err
	}

	xp, err := r.xp(ctx)
	if err != nil {
		return Progress{}, err
	}

	return Progress{
		CompletedLessonIDs: ids,
		LastActivity:       last,
		Trails:             progressTrails(r.catalog, completed),
		Quizzes:            quizzes,
		XP:                 xp,
	}, nil
}

func (r *Runtime) lastActivity(ctx context.Context) (*ActivityPath, error) {
	row, err := r.queries.GetLastActivity(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ActivityPath{
		TrailID:  row.TrailID,
		CourseID: row.CourseID,
		ModuleID: row.ModuleID,
		LessonID: row.LessonID,
	}, nil
}

func progressTrails(catalog Catalog, completed map[string]struct{}) []ProgressTrail {
	trails := make([]ProgressTrail, 0, len(catalog.Trails))
	for _, trail := range catalog.Trails {
		courses := make([]ProgressCourse, 0, len(trail.Courses))
		for _, course := range trail.Courses {
			modules := make([]ProgressModule, 0, len(course.Modules))
			for _, mod := range course.Modules {
				done, total := uniqueCompletion(mod.Lessons, completed)
				modules = append(modules, ProgressModule{ProgressNode: ProgressNode{ID: mod.ID, Completed: done, Total: total}})
			}
			done, total := uniqueCompletion(flattenCourseLessons(course), completed)
			courses = append(courses, ProgressCourse{
				ProgressNode: ProgressNode{ID: course.ID, Completed: done, Total: total},
				Modules:      modules,
			})
		}
		done, total := uniqueCompletion(flattenTrailLessons(trail), completed)
		trails = append(trails, ProgressTrail{
			ProgressNode: ProgressNode{ID: trail.ID, Completed: done, Total: total},
			Courses:      courses,
		})
	}
	return trails
}

func flattenCourseLessons(course Course) []CatalogLesson {
	var lessons []CatalogLesson
	for _, mod := range course.Modules {
		lessons = append(lessons, mod.Lessons...)
	}
	return lessons
}

func flattenTrailLessons(trail Trail) []CatalogLesson {
	var lessons []CatalogLesson
	for _, course := range trail.Courses {
		lessons = append(lessons, flattenCourseLessons(course)...)
	}
	return lessons
}

func uniqueCompletion(lessons []CatalogLesson, completed map[string]struct{}) (done, total int) {
	seen := make(map[string]struct{}, len(lessons))
	for _, lesson := range lessons {
		if _, ok := seen[lesson.ID]; ok {
			continue
		}
		seen[lesson.ID] = struct{}{}
		total++
		if _, ok := completed[lesson.ID]; ok {
			done++
		}
	}
	return done, total
}

func parseLessonFile(path string) (Lesson, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Lesson{}, err
	}

	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return Lesson{}, err
	}

	var meta frontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Lesson{}, fmt.Errorf("frontmatter: %w", err)
	}
	if meta.ID == "" {
		return Lesson{}, errors.New("frontmatter id is empty")
	}
	if meta.Title == "" {
		return Lesson{}, errors.New("frontmatter title is empty")
	}
	if body == "" {
		return Lesson{}, errors.New("markdown body is empty")
	}
	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return Lesson{}, err
	}

	return Lesson{
		ID:             meta.ID,
		Title:          meta.Title,
		BodyMarkdown:   body,
		QuizID:         meta.Quiz,
		Editorial:      editorial,
		ReadingMinutes: readingMinutes(body),
	}, nil
}

func splitFrontmatter(raw []byte) (frontmatter []byte, body string, err error) {
	const delim = "---"
	trimmed := bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !bytes.HasPrefix(trimmed, []byte(delim)) {
		return nil, "", errors.New("missing YAML frontmatter")
	}

	rest := trimmed[len(delim):]
	rest = bytes.TrimPrefix(rest, []byte("\n"))
	end := bytes.Index(rest, []byte("\n"+delim))
	if end < 0 {
		return nil, "", errors.New("unclosed YAML frontmatter")
	}

	fm := bytes.TrimSpace(rest[:end])
	bodyBytes := bytes.TrimSpace(rest[end+len("\n"+delim):])
	return fm, strings.TrimSpace(string(bodyBytes)), nil
}
