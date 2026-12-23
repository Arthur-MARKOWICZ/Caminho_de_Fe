package contentruntime

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"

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
	Related      []Related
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

// Package is the parsed and validated content package. It is immutable once
// built: a reload builds a new Package instead of changing this one.
type Package struct {
	lessons   map[string]Lesson
	quizzes   map[string]Quiz
	catalog   Catalog
	library   library
	glossary  []GlossaryTerm
	timeline  timeline
	prayers   prayers
	saints    saints
	devotions devotions
	virtues   virtues
	sins      sins

	lessonPaths map[string]string
	index       []searchDoc
}

type Runtime struct {
	pkg     atomic.Pointer[Package]
	source  Source
	reload  sync.Mutex // one reload at a time
	sqlDB   *sql.DB
	queries *db.Queries
}

type frontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string   `yaml:"id"`
	Title                string   `yaml:"title"`
	Quiz                 string   `yaml:"quiz"`
	Relacionados         []string `yaml:"relacionados"`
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

// content returns the package the caller must use for the whole operation.
// Each public method reads it once, so a request never mixes two packages.
func (r *Runtime) content() *Package {
	return r.pkg.Load()
}

// Build parses and validates the content package in fsys. Paths inside fsys
// are the package paths (lessons/x.md, catalog.yaml, ...). It does not touch
// the learner store.
func Build(fsys fs.FS) (*Package, error) {
	// lessons/ is optional like the other directories: the content store has
	// no empty directories, and a source with no document at all is
	// ErrNoContent before Build is called.
	files, err := fs.Glob(fsys, "lessons/*.md")
	if err != nil {
		return nil, fmt.Errorf("list lessons: %w", err)
	}

	p := &Package{lessons: make(map[string]Lesson, len(files))}
	lessonFile := make(map[string]string, len(files))
	for _, file := range files {
		lesson, err := parseLessonFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", file, err)
		}
		if prev, dup := lessonFile[lesson.ID]; dup {
			return nil, fmt.Errorf("lesson id %q repeated in %s and %s", lesson.ID, prev, file)
		}
		lessonFile[lesson.ID] = file
		p.lessons[lesson.ID] = lesson
	}

	if p.quizzes, err = loadQuizzes(fsys, p.lessons); err != nil {
		return nil, err
	}
	if p.catalog, err = loadCatalog(fsys, p.lessons); err != nil {
		return nil, err
	}
	if p.library, err = loadLibrary(fsys); err != nil {
		return nil, err
	}
	if p.glossary, err = loadGlossary(fsys); err != nil {
		return nil, err
	}
	if p.timeline, err = loadTimeline(fsys); err != nil {
		return nil, err
	}
	if p.prayers, err = loadPrayers(fsys); err != nil {
		return nil, err
	}
	if p.saints, err = loadSaints(fsys); err != nil {
		return nil, err
	}
	if p.sins, err = loadSins(fsys); err != nil {
		return nil, err
	}
	if p.devotions, err = loadDevotions(fsys, p.prayers); err != nil {
		return nil, err
	}
	if p.virtues, err = loadVirtues(fsys); err != nil {
		return nil, err
	}
	if err := resolveRelated(p); err != nil {
		return nil, err
	}
	p.lessonPaths = lessonPaths(p.catalog)
	p.index = buildIndex(p)
	return p, nil
}

// ErrNoContent means the content source has no published document at all.
var ErrNoContent = errors.New("no published content")

// Source gives the published content as a file system with the package
// layout. Each call returns a fresh snapshot.
type Source interface {
	Published(ctx context.Context) (fs.FS, error)
}

// Open opens the learner store described by store, applying pending
// migrations, and builds the content published by source.
func Open(ctx context.Context, store db.Config, source Source) (*Runtime, error) {
	sqlDB, err := db.Open(ctx, store)
	if err != nil {
		return nil, err
	}
	rt, err := OpenDB(ctx, sqlDB, source)
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return rt, nil
}

// OpenDB builds the content published by source on an already opened and
// migrated database, which the runtime then owns: Close closes it.
func OpenDB(ctx context.Context, sqlDB *sql.DB, source Source) (*Runtime, error) {
	pkg, err := buildFrom(ctx, source)
	if err != nil {
		return nil, err
	}
	rt := &Runtime{source: source, sqlDB: sqlDB, queries: db.New(sqlDB)}
	rt.pkg.Store(pkg)
	return rt, nil
}

// Reload builds the content currently published by the source and, only if
// it is valid, starts serving it. On error the previous content stays.
func (r *Runtime) Reload(ctx context.Context) error {
	r.reload.Lock()
	defer r.reload.Unlock()
	pkg, err := buildFrom(ctx, r.source)
	if err != nil {
		return err
	}
	r.pkg.Store(pkg)
	return nil
}

func buildFrom(ctx context.Context, source Source) (*Package, error) {
	fsys, err := source.Published(ctx)
	if err != nil {
		return nil, fmt.Errorf("read published content: %w", err)
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read published content: %w", err)
	}
	if len(entries) == 0 {
		return nil, ErrNoContent
	}
	return Build(fsys)
}

// DB expõe o pool do learner store, para o pacote auth abrir suas queries.
func (r *Runtime) DB() *sql.DB { return r.sqlDB }

func (r *Runtime) Close() error {
	if r == nil || r.sqlDB == nil {
		return nil
	}
	return r.sqlDB.Close()
}

func loadCatalog(fsys fs.FS, lessons map[string]Lesson) (Catalog, error) {
	const path = "catalog.yaml"
	raw, err := fs.ReadFile(fsys, path)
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
	lesson, ok := r.content().lessons[id]
	if !ok {
		return Lesson{}, ErrNotFound
	}
	return lesson, nil
}

func (r *Runtime) GetCatalog() (Catalog, error) {
	return r.content().catalog, nil
}

func (r *Runtime) CompleteLesson(ctx context.Context, learner LearnerID, id string) error {
	lesson, err := r.GetLesson(id)
	if err != nil {
		return err
	}
	if lesson.QuizID != "" {
		return ErrQuizRequired
	}
	at := nowSecond()

	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin complete %s: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	q := r.queries.WithTx(tx)

	if err := q.InsertLessonCompletion(ctx, db.InsertLessonCompletionParams{LearnerID: learner.uuid(), LessonID: id, CompletedAt: at}); err != nil {
		return fmt.Errorf("complete lesson %s: %w", id, err)
	}
	if _, err := awardLessonXP(ctx, q, learner, id, at); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit complete %s: %w", id, err)
	}
	return nil
}

func (r *Runtime) RecordActivity(ctx context.Context, learner LearnerID, trailID, courseID, moduleID, lessonID string) error {
	if !r.content().listsLesson(trailID, courseID, moduleID, lessonID) {
		return ErrInvalidActivity
	}
	return r.queries.UpsertLastActivity(ctx, db.UpsertLastActivityParams{
		LearnerID: learner.uuid(),
		TrailID:   trailID,
		CourseID:  courseID,
		ModuleID:  moduleID,
		LessonID:  lessonID,
		UpdatedAt: nowSecond(),
	})
}

func (p *Package) listsLesson(trailID, courseID, moduleID, lessonID string) bool {
	for _, trail := range p.catalog.Trails {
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

func (r *Runtime) Progress(ctx context.Context, learner LearnerID) (Progress, error) {
	p := r.content()
	rows, err := r.queries.ListLessonCompletions(ctx, learner.uuid())
	if err != nil {
		return Progress{}, err
	}
	ids := make([]string, 0, len(rows))
	completed := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		ids = append(ids, row.LessonID)
		completed[row.LessonID] = struct{}{}
	}

	last, err := r.lastActivity(ctx, learner)
	if err != nil {
		return Progress{}, err
	}

	quizzes, err := r.quizProgress(ctx, learner, p)
	if err != nil {
		return Progress{}, err
	}

	xp, err := r.xp(ctx, learner)
	if err != nil {
		return Progress{}, err
	}

	return Progress{
		CompletedLessonIDs: ids,
		LastActivity:       last,
		Trails:             progressTrails(p.catalog, completed),
		Quizzes:            quizzes,
		XP:                 xp,
	}, nil
}

func (r *Runtime) lastActivity(ctx context.Context, learner LearnerID) (*ActivityPath, error) {
	row, err := r.queries.GetLastActivity(ctx, learner.uuid())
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

func parseLessonFile(fsys fs.FS, file string) (Lesson, error) {
	raw, err := fs.ReadFile(fsys, file)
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
	related, err := parseRelated(meta.Relacionados)
	if err != nil {
		return Lesson{}, err
	}

	return Lesson{
		ID:             meta.ID,
		Title:          meta.Title,
		BodyMarkdown:   body,
		QuizID:         meta.Quiz,
		Editorial:      editorial,
		Related:        related,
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
