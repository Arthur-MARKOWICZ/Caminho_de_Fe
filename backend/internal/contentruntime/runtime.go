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

type Lesson struct {
	ID           string
	Title        string
	BodyMarkdown string
}

type Runtime struct {
	lessons map[string]Lesson
}

type frontmatter struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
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
	return rt, nil
}

func (r *Runtime) GetLesson(id string) (Lesson, error) {
	lesson, ok := r.lessons[id]
	if !ok {
		return Lesson{}, ErrNotFound
	}
	return lesson, nil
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
