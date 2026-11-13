package contentruntime

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

var ErrNotFound = errors.New("lesson not found")
var ErrInvalidCatalog = errors.New("invalid catalog")

type Lesson struct {
	ID           string
	Title        string
	BodyMarkdown string
}

type CatalogLesson struct {
	ID    string
	Title string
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

type Runtime struct {
	lessons map[string]Lesson
	catalog Catalog
}

type frontmatter struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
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

func Load(contentDir string) (*Runtime, error) {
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

	catalog, err := loadCatalog(contentDir, rt.lessons)
	if err != nil {
		return nil, err
	}
	rt.catalog = catalog
	return rt, nil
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
		mod.Lessons = append(mod.Lessons, CatalogLesson{ID: lesson.ID, Title: lesson.Title})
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

	return Lesson{
		ID:           meta.ID,
		Title:        meta.Title,
		BodyMarkdown: body,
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
